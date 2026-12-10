package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Fixtures below mirror the shape of real cashout API responses.

// cashoutJSON builds a single cashout object in the shape the API returns.
// decidedAt, paidAt and note are raw JSON values, e.g. `null` or `"2026-..."`.
func cashoutJSON(id int, status, decidedAt, paidAt, note string) string {
	return fmt.Sprintf(`{"id":%d,"status":%q,"amount":"5.00","currency":"USD","amount_usd":"5.00",`+
		`"payout_method":{"name":"PayPal"},"payment_details":"cashout-api-test-247639@example.com",`+
		`"publisher_note":%s,"requested_at":"2026-11-12T14:19:52-05:00","decided_at":%s,"paid_at":%s,`+
		`"end_user":{"id":74,"email":"cashout-api-test-247639@example.com"}}`,
		id, status, note, decidedAt, paidAt)
}

const (
	fixturePending  = `{"data":{"id":9,"status":"pending","amount":"5.00","currency":"USD","amount_usd":"5.00","payout_method":{"name":"PayPal"},"payment_details":"cashout-api-test-247639@example.com","publisher_note":null,"requested_at":"2026-11-12T14:19:52-05:00","decided_at":null,"paid_at":null,"end_user":{"id":74,"email":"cashout-api-test-247639@example.com"}}}`
	fixtureApproved = `{"data":{"id":9,"status":"approved","amount":"5.00","currency":"USD","amount_usd":"5.00","payout_method":{"name":"PayPal"},"payment_details":"cashout-api-test-247639@example.com","publisher_note":null,"requested_at":"2026-11-12T14:19:52-05:00","decided_at":"2026-11-24T11:19:43-05:00","paid_at":null,"end_user":{"id":74,"email":"cashout-api-test-247639@example.com"}}}`
	fixturePaid     = `{"data":{"id":9,"status":"paid","amount":"5.00","currency":"USD","amount_usd":"5.00","payout_method":{"name":"PayPal"},"payment_details":"cashout-api-test-247639@example.com","publisher_note":null,"requested_at":"2026-11-12T14:19:52-05:00","decided_at":"2026-11-24T11:19:43-05:00","paid_at":"2026-11-24T11:19:44-05:00","end_user":{"id":74,"email":"cashout-api-test-247639@example.com"}}}`
	fixtureRejected = `{"data":{"id":11,"status":"rejected","amount":"5.00","currency":"USD","amount_usd":"5.00","payout_method":{"name":"PayPal"},"payment_details":"cashout-api-test-247639@example.com","publisher_note":"Rejected by automated test fixture capture","requested_at":"2026-11-12T14:21:52-05:00","decided_at":"2026-11-24T11:19:44-05:00","paid_at":null,"end_user":{"id":74,"email":"cashout-api-test-247639@example.com"}}}`

	fixtureNotFound      = "{\n    \"message\": \"No query results for model [App\\\\Models\\\\GptSiteCashout].\"\n}"
	fixtureUnauthorized  = "{\n    \"message\": \"Unauthorized\"\n}"
	fixtureInvalidStatus = `{"error":"INVALID_STATUS","message":"Cashout request must be in approved status."}`
	fixtureBadFilter     = `{"message":"The selected status is invalid.","errors":{"status":["The selected status is invalid."]}}`
	fixtureEmptyPage     = `{"data":[],"next_after_id":null}`
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	old := DefaultApiUrl
	DefaultApiUrl = srv.URL
	t.Cleanup(func() {
		DefaultApiUrl = old
	})

	return NewClient("test-key")
}

// respond writes a status code and body.
func respond(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	io.WriteString(w, body)
}

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	tm, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatalf("bad time %q: %v", s, err)
	}
	return tm
}

// ---------- Models ----------

func TestCashout_DecodesPendingFixture(t *testing.T) {
	var resp SingleCashoutResponse
	if err := json.Unmarshal([]byte(fixturePending), &resp); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	c := resp.Data

	if c.ID != 9 || c.Status != StatusPending || c.Amount != "5.00" || c.Currency != "USD" {
		t.Errorf("scalar fields wrong: %+v", c)
	}
	if c.PayoutMethod.Name != "PayPal" {
		t.Errorf("payout method = %q", c.PayoutMethod.Name)
	}
	if c.PaymentDetails != "cashout-api-test-247639@example.com" {
		t.Errorf("payment details = %q", c.PaymentDetails)
	}
	if c.EndUser.ID != 74 || c.EndUser.Email != "cashout-api-test-247639@example.com" {
		t.Errorf("end user = %+v", c.EndUser)
	}
	if !c.RequestedAt.Equal(mustTime(t, "2026-11-12T14:19:52-05:00")) {
		t.Errorf("requested_at = %v", c.RequestedAt)
	}
	if c.PublisherNote != nil || c.DecidedAt != nil || c.PaidAt != nil {
		t.Errorf("null fields should decode to nil: note=%v decided=%v paid=%v",
			c.PublisherNote, c.DecidedAt, c.PaidAt)
	}
}

func TestCashout_DecodesPaidFixture(t *testing.T) {
	var resp SingleCashoutResponse
	if err := json.Unmarshal([]byte(fixturePaid), &resp); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	c := resp.Data

	if c.DecidedAt == nil || !c.DecidedAt.Equal(mustTime(t, "2026-11-24T11:19:43-05:00")) {
		t.Errorf("decided_at = %v", c.DecidedAt)
	}
	if c.PaidAt == nil || !c.PaidAt.Equal(mustTime(t, "2026-11-24T11:19:44-05:00")) {
		t.Errorf("paid_at = %v", c.PaidAt)
	}
}

// ---------- GetOne ----------

func TestGetOne_Success(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/cashouts/9" {
			t.Errorf("path = %s, want /cashouts/9", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Errorf("auth header = %q", got)
		}
		respond(w, http.StatusOK, fixturePending)
	})

	got, err := c.GetOne(9)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != 9 || got.Status != StatusPending {
		t.Errorf("got %+v", got)
	}
}

func TestGetOne_Errors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
	}{
		{"not found", http.StatusNotFound, fixtureNotFound},
		{"unauthorized", http.StatusUnauthorized, fixtureUnauthorized},
		{"server error", http.StatusInternalServerError, ``},
		{"malformed json", http.StatusOK, `{"data":{`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				respond(w, tt.status, tt.body)
			})
			if _, err := c.GetOne(9); err == nil {
				t.Fatal("expected an error, got nil")
			}
		})
	}
}

func TestGetOne_ErrorIncludesStatusCode(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		respond(w, http.StatusNotFound, fixtureNotFound)
	})
	_, err := c.GetOne(99999999)
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("error = %v, want it to mention 404", err)
	}
}

// ---------- GetAll ----------

func TestGetAll_FollowsCursorUntilNull(t *testing.T) {
	calls := 0
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path != "/cashouts" {
			t.Errorf("path = %s, want /cashouts", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Errorf("auth header = %q", got)
		}
		q := r.URL.Query()
		if q.Get("limit") != "50" {
			t.Errorf("limit = %q, want 50", q.Get("limit"))
		}
		switch q.Get("after_id") {
		case "":
			respond(w, http.StatusOK, fmt.Sprintf(`{"data":[%s,%s],"next_after_id":7}`,
				cashoutJSON(6, "paid", `"2026-11-13T09:16:29-05:00"`, `"2026-11-13T09:16:30-05:00"`, "null"),
				cashoutJSON(7, "paid", `"2026-11-13T09:17:30-05:00"`, `"2026-11-13T09:17:30-05:00"`, "null")))
		case "7":
			respond(w, http.StatusOK, fmt.Sprintf(`{"data":[%s],"next_after_id":null}`,
				cashoutJSON(8, "pending", "null", "null", "null")))
		default:
			t.Errorf("unexpected after_id %q", q.Get("after_id"))
			respond(w, http.StatusOK, fixtureEmptyPage)
		}
	})

	got, err := c.GetAll(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 2 {
		t.Errorf("made %d requests, want 2", calls)
	}
	wantIDs := []int{6, 7, 8}
	if len(got) != len(wantIDs) {
		t.Fatalf("got %d cashouts, want %d", len(got), len(wantIDs))
	}
	for i, id := range wantIDs {
		if got[i].ID != id {
			t.Errorf("cashout[%d].ID = %d, want %d", i, got[i].ID, id)
		}
	}
}

func TestGetAll_StatusFilter(t *testing.T) {
	tests := []struct {
		name       string
		status     *Status
		wantParam  string
		wantHasKey bool
	}{
		{"nil status omits param", nil, "", false},
		{"pending", ptr(StatusPending), "pending", true},
		{"rejected", ptr(StatusRejected), "rejected", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if q.Has("status") != tt.wantHasKey || q.Get("status") != tt.wantParam {
					t.Errorf("status param = %q (present=%v), want %q (present=%v)",
						q.Get("status"), q.Has("status"), tt.wantParam, tt.wantHasKey)
				}
				respond(w, http.StatusOK, fixtureEmptyPage)
			})
			if _, err := c.GetAll(tt.status); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestGetAll_EmptyResultIsEmptySlice(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		respond(w, http.StatusOK, fixtureEmptyPage)
	})
	got, err := c.GetAll(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil || len(got) != 0 {
		t.Errorf("got %#v, want empty non-nil slice", got)
	}
}

func TestGetAll_ErrorOnLaterPageFailsWholeCall(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("after_id") == "" {
			respond(w, http.StatusOK, fmt.Sprintf(`{"data":[%s],"next_after_id":9}`,
				cashoutJSON(9, "pending", "null", "null", "null")))
			return
		}
		respond(w, http.StatusInternalServerError, ``)
	})
	got, err := c.GetAll(nil)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if len(got) != 0 {
		t.Errorf("got %d partial results, want none", len(got))
	}
}

func TestGetAll_InvalidStatusFilter(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		respond(w, http.StatusUnprocessableEntity, fixtureBadFilter)
	})
	bogus := Status("bogus")
	if _, err := c.GetAll(&bogus); err == nil {
		t.Fatal("expected an error, got nil")
	}
}

// ---------- Approve / MarkPaid ----------

func TestActions_Success(t *testing.T) {
	tests := []struct {
		name       string
		call       func(*Client) (Cashout, error)
		wantPath   string
		fixture    string
		wantStatus Status
	}{
		{"approve", func(c *Client) (Cashout, error) { return c.Approve(9) }, "/cashouts/9/approve", fixtureApproved, StatusApproved},
		{"mark paid", func(c *Client) (Cashout, error) { return c.MarkPaid(9) }, "/cashouts/9/mark-paid", fixturePaid, StatusPaid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != tt.wantPath {
					t.Errorf("got %s %s, want POST %s", r.Method, r.URL.Path, tt.wantPath)
				}
				if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
					t.Errorf("auth header = %q", got)
				}
				respond(w, http.StatusOK, tt.fixture)
			})
			got, err := tt.call(c)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.ID != 9 || got.Status != tt.wantStatus {
				t.Errorf("got id=%d status=%s, want id=9 status=%s", got.ID, got.Status, tt.wantStatus)
			}
			if got.DecidedAt == nil {
				t.Error("decided_at should be set after a decision")
			}
		})
	}
}

func TestActions_InvalidStatusTransition(t *testing.T) {
	calls := map[string]func(*Client) (Cashout, error){
		"approve":   func(c *Client) (Cashout, error) { return c.Approve(9) },
		"mark paid": func(c *Client) (Cashout, error) { return c.MarkPaid(9) },
		"reject":    func(c *Client) (Cashout, error) { return c.Reject(9, "x") },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				respond(w, http.StatusForbidden, fixtureInvalidStatus)
			})
			got, err := call(c)
			if err == nil {
				t.Fatal("expected an error, got nil")
			}
			if !strings.Contains(err.Error(), "403") {
				t.Errorf("error = %v, want it to mention 403", err)
			}
			if got.ID != 0 {
				t.Errorf("got non-zero cashout on error: %+v", got)
			}
		})
	}
}

// ---------- Reject ----------

func TestReject_SendsReason(t *testing.T) {
	const reason = "Rejected by automated test fixture capture"
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/cashouts/11/reject" {
			t.Errorf("got %s %s, want POST /cashouts/11/reject", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Errorf("auth header = %q", got)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("content-type = %q, want application/json", ct)
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("request body is not valid JSON: %v", err)
		}
		if body["publisher_note"] != reason {
			t.Errorf("publisher_note = %q, want %q", body["publisher_note"], reason)
		}
		respond(w, http.StatusOK, fixtureRejected)
	})

	got, err := c.Reject(11, reason)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Status != StatusRejected {
		t.Errorf("status = %s, want rejected", got.Status)
	}
	if got.PublisherNote == nil || *got.PublisherNote != reason {
		t.Errorf("publisher note = %v, want %q", got.PublisherNote, reason)
	}
}

func TestReject_EscapesSpecialCharacters(t *testing.T) {
	const reason = `Bad "payout" details \ try again`
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("request body is not valid JSON: %v", err)
		}
		if body["publisher_note"] != reason {
			t.Errorf("publisher_note = %q, want %q", body["publisher_note"], reason)
		}
		respond(w, http.StatusOK, fixtureRejected)
	})
	if _, err := c.Reject(11, reason); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func ptr[T any](v T) *T { return &v }

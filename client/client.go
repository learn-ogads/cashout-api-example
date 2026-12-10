package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

var DefaultApiUrl string

type Client struct {
	apiKey string
}

// NewClient will create a new client with the API key provided
func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
	}
}

func (c *Client) getOnce(status *Status, afterId *int) (CashoutResponse, error) {
	baseUrl, err := url.Parse(DefaultApiUrl + "/cashouts")
	if err != nil {
		return CashoutResponse{}, err
	}

	// Prepare the query parameters
	params := url.Values{}

	// Return only requests in this status
	if status != nil {
		params.Add("status", string(*status))
	}

	// Return only requests with an ID larger than this
	if afterId != nil {
		params.Add("after_id", strconv.Itoa(*afterId))
	}

	params.Add("limit", "50")

	baseUrl.RawQuery = params.Encode()

	log.Printf("fetching URL with query params: %s", params.Encode())

	req, err := http.NewRequest(http.MethodGet, baseUrl.String(), nil)
	if err != nil {
		return CashoutResponse{}, err
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	reqClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := reqClient.Do(req)
	if err != nil {
		return CashoutResponse{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return CashoutResponse{}, fmt.Errorf("failed with status code: %v", resp.StatusCode)
	}

	// Decode the bodies response
	var response CashoutResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return CashoutResponse{}, err
	}

	return response, nil
}

// GetAll will get all cashouts for the current client
func (c *Client) GetAll(status *Status) ([]Cashout, error) {
	allCashouts := make([]Cashout, 0)
	var afterId *int

	for {
		response, err := c.getOnce(status, afterId)
		if err != nil {
			return []Cashout{}, err
		}

		allCashouts = append(allCashouts, response.Data...)

		// No next cursor means this was the last page
		if response.NextAfterId == nil {
			break
		}
		afterId = response.NextAfterId
	}

	return allCashouts, nil
}

// GetOne will fetch a single cashout by ID
func (c *Client) GetOne(id int) (Cashout, error) {
	url := DefaultApiUrl + "/cashouts/" + strconv.Itoa(id)
	log.Printf("fetching a single cashout with ID: %d", id)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return Cashout{}, err
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	reqClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := reqClient.Do(req)
	if err != nil {
		return Cashout{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Cashout{}, fmt.Errorf("failed with status code: %v", resp.StatusCode)
	}

	// Decode the bodies response
	var response SingleCashoutResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return Cashout{}, err
	}

	return response.Data, nil
}

// Approve will set a cashout as approved
func (c *Client) Approve(id int) (Cashout, error) {
	url := DefaultApiUrl + "/cashouts/" + strconv.Itoa(id) + "/approve"
	log.Printf("approving a cashout with ID: %d", id)

	req, err := http.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		return Cashout{}, err
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	reqClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := reqClient.Do(req)
	if err != nil {
		return Cashout{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Cashout{}, fmt.Errorf("failed with status code: %v", resp.StatusCode)
	}

	// Decode the bodies response
	var response SingleCashoutResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return Cashout{}, err
	}

	return response.Data, nil
}

// MarkPaid will mark an approved cashout as paid
func (c *Client) MarkPaid(id int) (Cashout, error) {
	url := DefaultApiUrl + "/cashouts/" + strconv.Itoa(id) + "/mark-paid"
	log.Printf("marking cashout paid with ID: %d", id)

	req, err := http.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		return Cashout{}, err
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	reqClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := reqClient.Do(req)
	if err != nil {
		return Cashout{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Cashout{}, fmt.Errorf("failed with status code: %v", resp.StatusCode)
	}

	// Decode the bodies response
	var response SingleCashoutResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return Cashout{}, err
	}

	return response.Data, nil
}

// Reject will reject a pending or approved cashout request. The reason is
// sent as the publisher note and shown to the end user.
func (c *Client) Reject(id int, reason string) (Cashout, error) {
	url := DefaultApiUrl + "/cashouts/" + strconv.Itoa(id) + "/reject"
	log.Printf("rejecting cashout with ID: %d", id)

	body, err := json.Marshal(map[string]string{
		"publisher_note": reason,
	})
	if err != nil {
		return Cashout{}, err
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return Cashout{}, err
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	reqClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := reqClient.Do(req)
	if err != nil {
		return Cashout{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Cashout{}, fmt.Errorf("failed with status code: %v", resp.StatusCode)
	}

	// Decode the bodies response
	var response SingleCashoutResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return Cashout{}, err
	}

	return response.Data, nil
}

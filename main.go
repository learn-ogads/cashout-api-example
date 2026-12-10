package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"ogads.com/cashouts-example/client"
)

func main() {
	// Load the env file
	err := godotenv.Load()
	if err != nil {
		log.Fatal("error loading .env file")
	}

	log.Println("starting the cashout api...")

	// Get the cashout API key
	apiKey, success := os.LookupEnv("CASHOUT_API_KEY")
	if !success {
		log.Fatal("error getting the CASHOUT_API_KEY")
	}

	// Set the cashout API url
	client.DefaultApiUrl = os.Getenv("CASHOUT_API_URL")

	// Create our custom cashout API client
	c := client.NewClient(apiKey)

	// Get all cashouts from the API
	response, err := c.GetAll(nil)
	if err != nil {
		log.Fatalf("failed getting response: %v", err)
	}

	fmt.Printf("finished getting a total of %d cashouts\n", len(response))
	fmt.Println("=========================================")

	// Get a cashouts ID
	cashoutID := response[12].ID

	// Get a single cashout by ID
	resp, err := c.GetOne(cashoutID)
	if err != nil {
		log.Fatalf("failed to get one cashout: %v", err)
	}

	fmt.Println(resp)
	fmt.Println("=========================================")

	// Mark a cashout as approved
	approved, err := c.Approve(cashoutID)
	if err != nil {
		log.Fatalf("failed to approve the cashout: %v", err)
	}

	fmt.Println(approved)
	fmt.Println("=========================================")

	/////////////////////////////////////////////////////////
	// Complete logic for cashing out with PayPal or provider
	/////////////////////////////////////////////////////////
	log.Println("finished paying out the user through paypal")
	fmt.Println("=========================================")

	// Mark the cashout as paid
	paid, err := c.MarkPaid(cashoutID)
	if err != nil {
		log.Fatalf("failed to mark cashout as paid: %v", err)
	}

	fmt.Println(paid)
	fmt.Println("=========================================")

	log.Println("finished the test application")
}

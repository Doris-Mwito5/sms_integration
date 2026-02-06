package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"test_sms/processor"

	"github.com/joho/godotenv"
)


func main() {

	if err := godotenv.Load(); err != nil {
		log.Println(" No .env file found")
	}
	username := os.Getenv("AFRICAS_TALKING_USERNAME")
	apiKey := os.Getenv("AFRICAS_TALKING_API_KEY")
	baseURL := os.Getenv("AFRICAS_TALKING_BASE_URL")

	if username == "" || apiKey == "" {
		log.Fatal("set .env variables")
	}

	smsService := &processor.SMSService{
		Username: username,
		ApiKey:   apiKey,
		BaseURL:  baseURL,
	}
	smsClient := processor.NewSMSClient(smsService, &http.Client{})

	to := "+254718127539"
	message := "Hello, this is a test SMS"
	smsResponse, err := smsClient.SendSMS(to, message)
	if err != nil {
		log.Fatalf("SendSMS failed: %v", err)
	}

	if err := smsClient.ValidateResponse(smsResponse); err != nil {
		log.Fatalf("ValidateResponse failed: %v", err)
	}

	fmt.Printf("SMS sent successfully to %s\n", to)
	fmt.Printf("Response: %+v\n", smsResponse)
}

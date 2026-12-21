package main

import (
	"bytes"
	"fmt"
	"log"
	"net/http"
	"time"

	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
)

const secretKey = "MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"

func main() {
	wh, err := standardwebhooks.NewWebhook(secretKey)
	if err != nil {
		log.Fatal(err)
	}

	ts := time.Now()
	id := "msg_123456"
	payload := []byte(`{"type": "payment.success", "amount": 500}`)

	signature, err := wh.Sign(id, ts, payload)
	if err != nil {
		log.Fatal(err)
	}

	req, err := http.NewRequest(http.MethodPost, "http://localhost:8001/wh", bytes.NewReader(payload))
	if err != nil {
		log.Fatal(err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(standardwebhooks.HeaderWebhookID, id)
	req.Header.Set(standardwebhooks.HeaderWebhookSignature, signature)
	req.Header.Set(standardwebhooks.HeaderWebhookTimestamp, fmt.Sprint(ts.Unix()))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	fmt.Println("Server responded with status:", resp.Status)
}
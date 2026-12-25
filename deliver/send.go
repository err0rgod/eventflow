// Package deliver sends signed webhook events to subscriber URLs.
//
// Every delivery is one HTTP POST signed with the subscriber's
// signing secret using the Standard Webhooks spec, so the subscriber
// can verify the request came from this platform.
package deliver

import (
	"bytes"
	"fmt"
	"net/http"
	"time"

	"github.com/err0rgod/eventflow/database"
	gonanoid "github.com/matoous/go-nanoid/v2"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
)

// client is shared across deliveries. The timeout bounds how long a
// slow subscriber can hold a worker before the attempt fails.
var client = &http.Client{Timeout: 5 * time.Second}

// SendOne POSTs body to one subscriber, signed with that subscriber's
// secret. A fresh message id and timestamp are generated per attempt.
//
// It returns an error when the request cannot be signed, cannot be
// sent, or the subscriber answers with a non-2xx status. The queue
// worker relies on that error to schedule a retry, so SendOne must
// never swallow failures.
func SendOne(body []byte, hook database.Webhook) error {
	wh, err := standardwebhooks.NewWebhook(hook.Secret)
	if err != nil {
		return err
	}
	id, err := gonanoid.New()
	if err != nil {
		return err
	}
	ts := time.Now()
	signature, err := wh.Sign(id, ts, body)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, hook.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(standardwebhooks.HeaderWebhookID, id)
	req.Header.Set(standardwebhooks.HeaderWebhookSignature, signature)
	req.Header.Set(standardwebhooks.HeaderWebhookTimestamp, fmt.Sprint(ts.Unix()))

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("subscriber returned %s", resp.Status)
	}
	return nil
}

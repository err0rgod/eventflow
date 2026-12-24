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

var client = &http.Client{Timeout: 5 * time.Second}

func Send(body []byte, hooks []database.Webhook) {
	for _, hook := range hooks {
		wh, err := standardwebhooks.NewWebhook(hook.Secret)
		if err != nil {
			continue
		}
		id, err := gonanoid.New()
		if err != nil {
			continue
		}
		ts := time.Now()
		signature, err := wh.Sign(id, ts, body)
		if err != nil {
			continue
		}

		req, err := http.NewRequest(http.MethodPost, hook.URL, bytes.NewReader(body))
		if err != nil {
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(standardwebhooks.HeaderWebhookID, id)
		req.Header.Set(standardwebhooks.HeaderWebhookSignature, signature)
		req.Header.Set(standardwebhooks.HeaderWebhookTimestamp, fmt.Sprint(ts.Unix()))

		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		resp.Body.Close()
	}
}
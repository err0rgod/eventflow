package webhook

import (
	"fmt"
	"net/http"

	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
)

const secretKey = "MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"

// this function will be discontinue as not the core part of our app
func Verify(payload []byte, headers http.Header) error {
	wh, err := standardwebhooks.NewWebhook(secretKey)
	if err != nil {
		fmt.Println(err)
	}
	return wh.Verify(payload, headers)
}

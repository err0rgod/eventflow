package deliver

import (
	"bytes"
	"net/http"
	"time"
)

var client = &http.Client{Timeout: 5 * time.Second}

func Send(body []byte, urls []string) {
	for _, url := range urls {
		req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			continue
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		resp.Body.Close()
	}
}
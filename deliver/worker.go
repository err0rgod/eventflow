package deliver

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/err0rgod/eventflow/database"
	"github.com/hibiken/asynq"
)

// HandleDeliverTask processes one queued delivery task: it decodes the
// payload and POSTs the event to the single subscriber it names.
//
// Returning an error tells Asynq the attempt failed, which triggers a
// retry with backoff until the task's MaxRetry budget is spent.
func HandleDeliverTask(ctx context.Context, t *asynq.Task) error {
	var p database.DeliverPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("bad payload: %w", err)
	}
	return SendOne([]byte(p.Body), database.Webhook{URL: p.URL, Secret: p.Secret})
}

// StartWorker runs the Asynq worker that consumes delivery tasks from
// Redis. It blocks, so callers should start it in its own goroutine.
func StartWorker() {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6370"
	}
	srv := asynq.NewServer(
		asynq.RedisClientOpt{Addr: addr},
		asynq.Config{Concurrency: 10},
	)
	mux := asynq.NewServeMux()
	mux.HandleFunc(database.TaskDeliverWebhook, HandleDeliverTask)
	if err := srv.Run(mux); err != nil {
		log.Fatal(err)
	}
}

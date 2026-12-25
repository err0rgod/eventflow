package database

import (
	"encoding/json"

	"github.com/hibiken/asynq"
)

// TaskDeliverWebhook names the task type the worker consumes.
const TaskDeliverWebhook = "webhook:deliver"

// DeliverPayload is one queued delivery: a single subscriber and the
// event body to POST to it. One task per subscriber, so a retry only
// resends to the subscriber that failed.
type DeliverPayload struct {
	URL    string `json:"url"`
	Secret string `json:"secret"`
	Body   string `json:"body"`
}

var queue *asynq.Client

// SetupRedis connects the enqueue client. Call it once at startup,
// before any publish.
func SetupRedis() {
	queue = asynq.NewClient(asynq.RedisClientOpt{Addr: getEnv("REDIS_ADDR", "localhost:6370")})
}

// EnqueueDelivery queues one delivery task. MaxRetry(5) means Asynq
// re-runs the task with backoff, up to five retries, when the worker
// reports a failure.
func EnqueueDelivery(hook Webhook, body []byte) error {
	payload, err := json.Marshal(DeliverPayload{
		URL:    hook.URL,
		Secret: hook.Secret,
		Body:   string(body),
	})
	if err != nil {
		return err
	}
	task := asynq.NewTask(TaskDeliverWebhook, payload)
	_, err = queue.Enqueue(task, asynq.MaxRetry(5))
	return err
}

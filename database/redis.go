package database

import (
	"encoding/json"
	"os"
	"strconv"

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

// redisDB reads REDIS_DB so eventflow can use its own logical
// database on a Redis server shared with other apps.
func redisDB() int {
	if v := os.Getenv("REDIS_DB"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return 0
}

// RedisOpt returns the connection settings shared by the enqueue
// client and the worker, so both always hit the same Redis database.
func RedisOpt() asynq.RedisClientOpt {
	return asynq.RedisClientOpt{
		Addr: getEnv("REDIS_ADDR", "localhost:6370"),
		DB:   redisDB(),
	}
}

// SetupRedis connects the enqueue client. Call it once at startup,
// before any publish.
func SetupRedis() {
	queue = asynq.NewClient(RedisOpt())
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

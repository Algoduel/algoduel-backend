// Package judgequeue передаёт посылки подсистеме проверки через Redis Streams.
// Имена потоков и формат сообщений задаёт общий модуль algoduel-api.
package judgequeue

import (
	"context"
	"encoding/json"
	"fmt"

	api "github.com/algoduel/algoduel-api"
	"github.com/redis/go-redis/v9"
)

// payloadField — поле сообщения с JSON, оговорённое в контракте.
const payloadField = "payload"

// Publisher ставит посылки в очередь на проверку.
type Publisher struct {
	rdb *redis.Client
}

func NewPublisher(rdb *redis.Client) *Publisher {
	return &Publisher{rdb: rdb}
}

// Publish добавляет посылку в поток api.StreamSubmissions.
func (p *Publisher) Publish(ctx context.Context, s api.Submission) error {
	payload, err := json.Marshal(s)
	if err != nil {
		return fmt.Errorf("judgequeue: encode submission %s: %w", s.ID, err)
	}
	err = p.rdb.XAdd(ctx, &redis.XAddArgs{
		Stream: api.StreamSubmissions,
		Values: map[string]any{payloadField: payload},
	}).Err()
	if err != nil {
		return fmt.Errorf("judgequeue: publish submission %s: %w", s.ID, err)
	}
	return nil
}

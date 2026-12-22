package judgequeue

import (
	"encoding/json"
	"os"
	"testing"

	api "github.com/algoduel/algoduel-api"
	goredis "github.com/redis/go-redis/v9"

	"github.com/algoduel/algoduel-backend/internal/redis"
)

func TestPublish(t *testing.T) {
	url := os.Getenv("TEST_REDIS_URL")
	if url == "" {
		t.Skip("TEST_REDIS_URL is not set")
	}
	ctx := t.Context()
	rdb, err := redis.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer rdb.Close()

	// Поток общий, поэтому читаем только то, что добавлено после этого места.
	last := "0-0"
	if msgs, err := rdb.XRevRangeN(ctx, api.StreamSubmissions, "+", "-", 1).Result(); err != nil {
		t.Fatal(err)
	} else if len(msgs) > 0 {
		last = msgs[0].ID
	}

	want := api.Submission{
		ID: "sub-1", MatchID: "m-1", Round: 2, PlayerID: "u-1",
		ProblemID: "sort-numbers", Language: api.LangCPP, Source: "int main() {}\n",
	}
	if err := NewPublisher(rdb).Publish(ctx, want); err != nil {
		t.Fatal(err)
	}

	streams, err := rdb.XRead(ctx, &goredis.XReadArgs{
		Streams: []string{api.StreamSubmissions, last}, Count: 1, Block: -1,
	}).Result()
	if err != nil {
		t.Fatal(err)
	}
	msg := streams[0].Messages[0]
	defer rdb.XDel(ctx, api.StreamSubmissions, msg.ID)

	payload, ok := msg.Values["payload"].(string)
	if !ok {
		t.Fatalf("no payload field in %v", msg.Values)
	}
	var got api.Submission
	if err := json.Unmarshal([]byte(payload), &got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

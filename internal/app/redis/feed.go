package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/one-compressive/web-backend-availability/internal/app/ds"
)

// FeedBatch atomically keeps the first generated batch when requests race.
func (c *Client) FeedBatch(ctx context.Context, session string, batch int, generate func() ([]ds.Component, error)) ([]ds.Component, error) {
	key := fmt.Sprintf("%sfeed.cards.v2.%s.%d", servicePrefix, session, batch)
	values, err := c.client.LRange(ctx, key, 0, -1).Result()
	if err != nil {
		return nil, err
	}
	if len(values) == 0 {
		cards, err := generate()
		if err != nil {
			return nil, err
		}
		if len(cards) == 0 {
			return []ds.Component{}, nil
		}
		args := make([]interface{}, 0, len(cards)+1)
		args = append(args, int64((24 * time.Hour).Seconds()))
		for i, card := range cards {
			data, err := json.Marshal(struct {
				ds.Component
				Position int `json:"position"`
			}{Component: card, Position: batch*100 + i + 1})
			if err != nil {
				return nil, err
			}
			args = append(args, string(data))
		}
		script := `if redis.call('EXISTS', KEYS[1]) == 0 then for i=2,#ARGV do redis.call('RPUSH',KEYS[1],ARGV[i]) end redis.call('EXPIRE',KEYS[1],ARGV[1]) end return redis.call('LRANGE',KEYS[1],0,-1)`
		values, err = c.client.Eval(ctx, script, []string{key}, args...).StringSlice()
		if err != nil {
			return nil, err
		}
	}
	result := make([]ds.Component, 0, len(values))
	for _, value := range values {
		var card ds.Component
		if err := json.Unmarshal([]byte(value), &card); err != nil {
			return nil, err
		}
		result = append(result, card)
	}
	return result, nil
}

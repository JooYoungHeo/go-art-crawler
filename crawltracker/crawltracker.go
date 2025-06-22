package crawltracker

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type CrawlTracker struct {
	redisClient *redis.Client
	prefix string
}

func NewCrawlTracker(redisClient *redis.Client) *CrawlTracker {
	return &CrawlTracker{redisClient: redisClient, prefix: "sac"}
}

func (c *CrawlTracker) IsAlreadyCrawled(ctx context.Context, key string) (bool, error) {
	sacKey := c.getKey(key)
	res, err := c.redisClient.Get(ctx, sacKey).Result()
	switch {
	case err == redis.Nil:
		return false, nil
	case err != nil:
		return false, err
	default:
		return strconv.ParseBool(res)
	}
}

func (c *CrawlTracker) MarkAsCrawled(ctx context.Context, keys []string, ttl time.Duration) (error) {
	pipe := c.redisClient.Pipeline()
	for _, key := range keys {
		sacKey := c.getKey(key)
		pipe.Set(ctx, sacKey, 1, ttl)
	}

	_, err := pipe.Exec(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (c *CrawlTracker) getKey(key string) string {
	sacKey := fmt.Sprintf("%s:%s", c.prefix, key)
	return sacKey
}

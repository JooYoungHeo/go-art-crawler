package crawltracker

import (
	"context"
	"fmt"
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
	return c.redisClient.Get(ctx, sacKey).Bool()
}

func (c *CrawlTracker) MarkAsCrawled(ctx context.Context, key string, ttl time.Duration) (error) {
	sacKey := c.getKey(key)
	return c.redisClient.Set(ctx, sacKey, 1, ttl).Err()
}

func (c *CrawlTracker) getKey(key string) string {
	sacKey := fmt.Sprintf("%s:%s", c.prefix, key)
	return sacKey
}

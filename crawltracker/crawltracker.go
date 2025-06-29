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

func (c *CrawlTracker) IsAlreadyCrawled(ctx context.Context, date time.Time, showNumber string) (bool, error) {
	key := c.getKey(date)
	sacField := c.getField(showNumber)
	res, err := c.redisClient.HGet(ctx, key, sacField).Result()
	switch {
	case err == redis.Nil:
		return false, nil
	case err != nil:
		return false, err
	default:
		return strconv.ParseBool(res)
	}
}

func (c *CrawlTracker) MarkAsCrawled(ctx context.Context, date time.Time, showNumberList []string, ttl time.Duration) (error) {
	pipe := c.redisClient.Pipeline()
	key := c.getKey(date)
	for _, showNumber := range showNumberList {
		sacField := c.getField(showNumber)
		pipe.HSet(ctx, key, sacField, 1)
	}
	pipe.Expire(ctx, key, ttl)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (c *CrawlTracker) getKey(date time.Time) string {
	key := fmt.Sprintf("crawl:%s", date.Format("20060102"))
	return key
}

func (c *CrawlTracker) getField(showNumber string) string {
	sacKey := fmt.Sprintf("%s:%s", c.prefix, showNumber)
	return sacKey
}

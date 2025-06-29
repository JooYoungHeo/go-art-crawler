package main

import (
	"fmt"
	"go-art-crawler/configs"
	"go-art-crawler/crawler"
	crawlerdetail "go-art-crawler/crawler/detail"
	crawlerlist "go-art-crawler/crawler/list"
	crawltracker "go-art-crawler/crawltracker"
	"go-art-crawler/models"
	"go-art-crawler/scheduler"
	"go-art-crawler/slack"
	"log"
	"os"
	"reflect"
	"sync"

	"github.com/redis/go-redis/v9"
)

func crawlWorker(workerId int, crawlChannel <-chan crawler.Crawler, wg *sync.WaitGroup) {
	defer wg.Done()

	for crawler := range crawlChannel {
		crawler.Crawl()
		fmt.Printf("#%d worker crawl %s done\n", workerId, reflect.TypeOf(crawler).Elem().Name())
	}
}

func main() {
	env := os.Getenv("GO_ENV")
	loader, err := configs.NewLoader(env)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Load Config", loader.Config.Env, loader.Config.SlackToken)

	var slackWg sync.WaitGroup
	slackWg.Add(1)

  redisAddr := fmt.Sprintf("%s:%d", loader.Config.Redis.Host, loader.Config.Redis.Port)
  redisClient := redis.NewClient(&redis.Options{
    Addr: redisAddr,
  })
	crawlTracker := crawltracker.NewCrawlTracker(redisClient)
	slackClient := slack.NewSlackClient(loader.Config, crawlTracker)

	ts, err  := slackClient.SendJobMessage()
	if err != nil {
		log.Fatal(err)
	}

	slackChan := make(chan models.DailyShowInfo)
  go func () {
		defer slackWg.Done()
		slackClient.Consume(slackChan, ts)
	}()

  sacCrawler := crawlerlist.NewSacCrawler()
  sacScraper := crawlerdetail.NewSacScraper()
  runner := scheduler.NewRunner(loader.Config, sacCrawler, crawlTracker, sacScraper)
  runner.Run(slackChan)

	slackWg.Wait()
  redisClient.Close()
}

// TODO : 타임존 맞춰야함
// TODO : 만약 정보가 하나도 없을 경우 슬랙 메시지 넣기 (잡이 제대로 돌았는지에 대한 체크)
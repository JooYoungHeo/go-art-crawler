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
	slackChan := make(chan models.DailyShowInfo)
  go func () {
		defer slackWg.Done()
		slackClient.Consume(slackChan)
	}()

  sacCrawler := crawlerlist.NewSacCrawler()
  sacScraper := crawlerdetail.NewSacScraper()
  runner := scheduler.NewRunner(loader.Config, sacCrawler, crawlTracker, sacScraper)
  runner.Run(slackChan)

	slackWg.Wait()
  redisClient.Close()
}

// TODO : 슬랙 처리 형태 바꾸기(날짜별로 메세지 보냈던 것을 스레드로 달리게끔)
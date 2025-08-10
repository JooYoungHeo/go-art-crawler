package scheduler

import (
	"context"
	"go-art-crawler/configs"
	crawlerdetail "go-art-crawler/crawler/detail"
	crawlerlist "go-art-crawler/crawler/list"
	crawltracker "go-art-crawler/crawltracker"
	"go-art-crawler/models"
	"go-art-crawler/util"
	"log"
	"sort"
	"sync"
	"time"
)

type Runner struct {
	durationInDays int
	threshold int
  config *configs.Config
	crawler *crawlerlist.SacCrawler
	crawlTracker *crawltracker.CrawlTracker
  scraper *crawlerdetail.SacScraper
}

func NewRunner(config *configs.Config, crawler *crawlerlist.SacCrawler, crawlTracker *crawltracker.CrawlTracker, scraper *crawlerdetail.SacScraper) *Runner {
	return &Runner{durationInDays: config.DurationInDays, threshold: config.Threshold, crawlTracker: crawlTracker, crawler: crawler, scraper: scraper}
}

func (r *Runner) Run(slackChan chan<- models.DailyShowInfo) {
  monthDates := r.groupDatesByMonth()

	artCenterDailyScheduleList, err := r.crawler.CrawlByMonth(monthDates)
	if err != nil {
		log.Println("Crawl Error", err)
		return
	}

  parentCtx, parentCancel := context.WithCancel(context.Background())
  defer parentCancel()
	var wg sync.WaitGroup
	limitParallel := make(chan struct{}, r.threshold)

	for _, dailySchedule := range artCenterDailyScheduleList {
		limitParallel <- struct{}{}
		wg.Add(1)

		go func(dailySchedule models.ArtCenterDailySchedule, parentCtx context.Context) {
			defer wg.Done()
			defer func() { <-limitParallel }()

			filteredShows := make([]models.ArtCenterShowInfo, 0, len(dailySchedule.Shows))
			for _, show := range dailySchedule.Shows {
        ctx, cancel := context.WithTimeout(parentCtx, 10 * time.Second)
        defer cancel()

				isAlreadyCrawled, err := r.crawlTracker.IsAlreadyCrawled(ctx, dailySchedule.Date, show.ShowNumber)
				if err != nil {
					log.Println("IsAlreadyCrawled Error", err)
					continue
				}

				if !isAlreadyCrawled {
					filteredShows = append(filteredShows, show)
				}
			}

			if len(filteredShows) == 0 {
				return
			}

      detailShowList := make([]models.ArtCenterShowInfo, 0, len(filteredShows))
      for _, artCenterShow := range filteredShows {
  			isRegistered, programTag, crawlErr := r.scraper.Scrape(artCenterShow.Url, artCenterShow.Title, artCenterShow.ShowNumber)
        if crawlErr != nil {
          log.Println("Scrape Error", crawlErr)
					continue
        }
				if !isRegistered {
					continue
				}

				artCenterShow.Tag = programTag
        detailShowList = append(detailShowList, artCenterShow)
      }

			slackChan <- models.DailyShowInfo{Date: dailySchedule.Date, Shows: detailShowList}
		}(dailySchedule, parentCtx)
	}

	wg.Wait()
	close(slackChan)
}

func (r *Runner) groupDatesByMonth() []models.MonthDates {
  start := util.NowKST().AddDate(0, 0, 1)
  monthMap := make(map[int]*models.MonthDates)
  for i := 0; i < r.durationInDays; i++ {
    date := start.AddDate(0, 0, i)
    key := date.Year() * 100 + int(date.Month())
    if _, exists := monthMap[key]; !exists {
      monthMap[key] = &models.MonthDates{ Month: int(date.Month()) }
    }
    monthMap[key].Dates = append(monthMap[key].Dates, date)
  }
  
  monthKeys := make([]int, 0, len(monthMap))
  for monthKey := range monthMap {
    monthKeys = append(monthKeys, monthKey)
  }
  sort.Ints(monthKeys)

  result := make([]models.MonthDates, 0, len(monthKeys))
  for _, monthKey := range monthKeys {
    result = append(result, *monthMap[monthKey])
  }

  return result
}

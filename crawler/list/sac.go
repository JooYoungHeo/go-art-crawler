package crawlerlist

import (
	"context"
	"fmt"
	"go-art-crawler/models"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/chromedp/chromedp"
)

type SacCrawler struct {
	url string
}

func NewSacCrawler() *SacCrawler {
	const url = "https://www.sac.or.kr/site/main/program/schedule"
	return &SacCrawler{url: url}
}

func (c *SacCrawler) CrawlByMonth(monthDates []models.MonthDates) ([]models.ArtCenterDailySchedule, error) {
  var parentCtx context.Context
  var parentCancel context.CancelFunc
  var ctx context.Context
  var cancel context.CancelFunc
  maxRetries := 3
  attempts := 0
  var pageMonthText string

  for {
    attempts += 1

    if parentCancel != nil {
      parentCancel()
    }

    // parentCtx, parentCancel := chromedp.NewContext(context.Background(), chromedp.WithDebugf(log.Printf))
    parentCtx, parentCancel = chromedp.NewContext(context.Background())
    tmpCtx, tmpCancel := context.WithTimeout(parentCtx, 30 * time.Second)

    err := chromedp.Run(tmpCtx,
      chromedp.Navigate(c.url),
      chromedp.WaitVisible("#btn_cate_2.placeSelect"),
      chromedp.Click("#btn_cate_2.placeSelect", chromedp.NodeVisible),
      chromedp.WaitVisible("#cal_top_month.month"),
      chromedp.Text("#cal_top_month.month", &pageMonthText, chromedp.ByQuery),
    )

    if err == nil {
      ctx, cancel = tmpCtx, tmpCancel
      break
    }

    tmpCancel()

    if attempts > maxRetries {
      parentCancel()
      // return "", fmt.Errorf("chromedp 실행 실패: %w", err)
    }

    fmt.Printf("실패, 재시도 중... (attempt: %d/%d)\n", attempts, maxRetries)
    time.Sleep(5 * time.Second)
  }

  defer cancel()
  defer parentCancel()

  firstMonth := monthDates[0].Month
  // 정규표현식을 사용하여 숫자 추출해 정수로 변환
	re := regexp.MustCompile(`\d+`)
	match := re.FindString(pageMonthText)
	pageCurrentMonth, err := strconv.Atoi(match)
	if err != nil {
		// TODO
	}

	if firstMonth != pageCurrentMonth {
		err = chromedp.Run(ctx,
			chromedp.WaitReady("#moveNextMonth"),
			chromedp.Evaluate(`document.querySelector('#moveNextMonth').click()`, nil),
		)
		if err != nil {
			// TODO
		}
	}

  var artCenterDailyScheduleList []models.ArtCenterDailySchedule
  
  for _, monthDate := range monthDates {
    var checkScheduleLoaded string
    err = chromedp.Run(ctx,
      chromedp.ActionFunc(func(ctx context.Context) error {
        for {
          err := chromedp.InnerHTML("#cal_tab1.schedule-table.schedule-pc table tbody tr:nth-child(3) td:first-child", &checkScheduleLoaded, chromedp.ByQuery).Do(ctx)
          if err != nil {
            return err
          }
          if checkScheduleLoaded != "" {
            return nil
          }
          time.Sleep(100 * time.Millisecond)
          if err := ctx.Err(); err != nil {
            return err
          }
        }
      }),
    )
    if err != nil {
      //
    }

    var content string
    err = chromedp.Run(ctx,
      chromedp.WaitVisible("#cal_tab1.schedule-table.schedule-pc", chromedp.ByQuery),
      chromedp.OuterHTML("#cal_tab1.schedule-table.schedule-pc", &content, chromedp.ByQuery),
    )
    if err != nil {
      //
    }

    dates := monthDate.Dates
    doc, err := goquery.NewDocumentFromReader(strings.NewReader(content))
    if err != nil {
      return artCenterDailyScheduleList, err
    }

    doc.Find("tbody tr td.Td1").Each(func(tdIndex int, tdSelection *goquery.Selection) {
      tdDay := tdSelection.Contents().Not("ul").Text()
      tdDay = strings.TrimSpace(tdDay)
      tdDayInt, _ := strconv.Atoi(tdDay)

			targetDate, isContainDate := c.getTargetDate(dates, tdDayInt)
			if !isContainDate {
				fmt.Printf("Not in dates, Day: %d\n", tdDayInt)
        return
			}

      var artCenterShowList []models.ArtCenterShowInfo
      tdSelection.Find("ul.show li").EachWithBreak(func(liIndex int, liSelection *goquery.Selection) bool {
        showTitle := liSelection.Find("div.show-item h3").Text()
        onclickAttr, exists := liSelection.Find("a").Attr("onclick")

        if !exists {
          fmt.Printf("No onclick attr, Day: %d\n", tdDayInt)
          return false
        }

        re := regexp.MustCompile(`detailView\((\d+),`)
        matches := re.FindStringSubmatch(onclickAttr)
        if len(matches) <= 1 {
          fmt.Printf("Invalid detailView: %s, Day: %d\n", onclickAttr, tdDayInt)
          return false
        }

        showNumber := matches[1]
        showUrl := fmt.Sprintf("https://www.sac.or.kr/site/main/show/show_view?SN=%s", showNumber)
        artCenterShow := models.ArtCenterShowInfo{Url: showUrl, Title: showTitle, ShowNumber: showNumber}
        fmt.Printf("YY %v\n", artCenterShow)

        artCenterShowList = append(artCenterShowList, artCenterShow)
        return true
      })

      if len(artCenterShowList) != 0 {
        artCenterDailyScheduleList = append(artCenterDailyScheduleList, models.ArtCenterDailySchedule{
					Date: targetDate,
          Shows: artCenterShowList,
        })
      }
    })

    err = chromedp.Run(ctx,
			chromedp.WaitReady("#moveNextMonth"),
			chromedp.Evaluate(`document.querySelector('#moveNextMonth').click()`, nil),
		)
    time.Sleep(2 * time.Second)
  }

  return artCenterDailyScheduleList, nil
}

func (c *SacCrawler) getTargetDate(slice []time.Time, targetDay int) (time.Time, bool) {
	for _, item := range slice {
		if item.Day() == targetDay {
			return item, true
		}
	}

	return time.Time{}, false
}

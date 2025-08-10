package slack

import (
	"context"
	"fmt"
	"go-art-crawler/configs"
	"go-art-crawler/models"
	"log"
	"strings"
	"time"

	crawltracker "go-art-crawler/crawltracker"
	"go-art-crawler/util"

	"github.com/slack-go/slack"
)

type SlackClient struct {
	config *configs.Config
	client *slack.Client
	crawlTracker *crawltracker.CrawlTracker
}

func NewSlackClient(config *configs.Config, crawlTracker *crawltracker.CrawlTracker) *SlackClient {
	client := slack.New(config.SlackToken)
	return &SlackClient{config: config, client: client, crawlTracker: crawlTracker}
}

func (slackClient *SlackClient) Consume(ch <-chan models.DailyShowInfo, threadTs string) error {
	for show := range ch {
		if len(show.Shows) == 0 {
			continue
		}

		slackClient.sendDailyInfoToThread(show, threadTs)
	}

	_, _, err := slackClient.client.PostMessage(
		slackClient.config.ChannelId,
		slack.MsgOptionText(":dart: *Task Done!*", false),
		slack.MsgOptionTS(threadTs),
	)
	if err != nil {
		log.Println("failed to send slack message:", err)
		return nil
	}
	
	return nil
}

func (slackClient *SlackClient) sendDailyInfoToThread(dailyShowInfo models.DailyShowInfo, threadTs string) error {
	date := dailyShowInfo.Date
	targetMonth := int(date.Month())
	targetDay := int(date.Day())
	var dailyThread strings.Builder
	title := fmt.Sprintf("• %02d월 %02d일 공연 정보", targetMonth, targetDay)
	dailyThread.WriteString(title)

	parentCtx, parentCancel := context.WithCancel(context.Background())
	defer parentCancel()

	for _, detailShowInfo := range dailyShowInfo.Shows {
		showInfo := fmt.Sprintf("\n    ○ <%s|%s>", detailShowInfo.Url, slackClient.sanitizeTitle(detailShowInfo.Title))
		tagInfo := fmt.Sprintf("\n       ▹ %s", detailShowInfo.Tag)
		dailyThread.WriteString(showInfo)
		dailyThread.WriteString(tagInfo)
	}

	_, _, err := slackClient.client.PostMessage(
		slackClient.config.ChannelId,
		slack.MsgOptionText(dailyThread.String(), false),
		slack.MsgOptionTS(threadTs),
		slack.MsgOptionDisableLinkUnfurl(),
	)
	if err != nil {
		return err
	}

	err = slackClient.mark(parentCtx, dailyShowInfo)
	if err != nil {
		return err
	}

	return nil
}

func (slackClient *SlackClient) sanitizeTitle(title string) string {
	title = strings.ReplaceAll(title, "<", "&lt;")
	title = strings.ReplaceAll(title, ">", "&gt;")

	return title
}

func (slackClient *SlackClient) mark(parentCtx context.Context, dailyShowInfo models.DailyShowInfo) error {
	now := util.NowKST()
	diff := dailyShowInfo.Date.Sub(now)
	ttl := time.Hour * 24
	if diff > 0 {
		ttl += diff
	}

	showNumberList := make([]string, len(dailyShowInfo.Shows))
	for i, detailShowInfo := range dailyShowInfo.Shows {
		showNumberList[i] = detailShowInfo.ShowNumber
	}

	ctx, cancel := context.WithTimeout(parentCtx, 10 * time.Second)
	defer cancel()

	err := slackClient.crawlTracker.MarkAsCrawled(ctx, dailyShowInfo.Date, showNumberList, ttl)
	if err != nil {
		return err
	}

	return nil
}

func (slackClient *SlackClient) SendJobMessage() (string, error) {
	nowKst := util.NowKST()
	nowMonth := int(nowKst.Month())
	nowDay := nowKst.Day()
	nowHour := nowKst.Hour()
	title := fmt.Sprintf("%d월 %d일 %d시 run Task", nowMonth, nowDay, nowHour)
	_, ts, err := slackClient.client.PostMessage(slackClient.config.ChannelId, slack.MsgOptionText(title, false))
	if err != nil {
		return "", err
	}

	return ts, nil
}
package slack

import (
	"bytes"
	"context"
	"fmt"
	"go-art-crawler/configs"
	"go-art-crawler/models"
	"strings"
	"time"

	crawltracker "go-art-crawler/crawltracker"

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

func (slackClient *SlackClient) Consume(ch <-chan models.DailyShowInfo) error {
	for show := range ch {
		if len(show.Shows) == 0 {
			continue
		}

		slackClient.sendMessage(show)
	}
	
	return nil
}

func (slackClient *SlackClient) sendMessage(dailyshowInfo models.DailyShowInfo) error {
	date := dailyshowInfo.Date
	targetMonth := int(date.Month())
	targetDay := int(date.Day())
	title := fmt.Sprintf("%d월 %d일 공연 정보", targetMonth, targetDay)
	_, ts, err := slackClient.client.PostMessage(slackClient.config.ChannelId, slack.MsgOptionText(title, false))
	if err != nil {
		return err
	}

	parentCtx, parentCancel := context.WithCancel(context.Background())
	defer parentCancel()

	if len(dailyshowInfo.Shows) == 0 {
		showComment := "> 예정 공연이 없습니다."
		_, _, err = slackClient.client.PostMessage(
			slackClient.config.ChannelId,
			slack.MsgOptionText(showComment, false),
			slack.MsgOptionTS(ts),
			slack.MsgOptionDisableLinkUnfurl(),
		)
		if err != nil {
			return err
		}
		return nil
	}

	for _, detailShowInfo := range dailyshowInfo.Shows {
		comment := fmt.Sprintf("• <%s|%s>", detailShowInfo.Url, slackClient.sanitizeTitle(detailShowInfo.Title))
		
		if detailShowInfo.ImageBuffer.Len() == 0 {
			extraComment := "> 프로그램 소개 내용이 아직 없습니다."
			_, _, err := slackClient.client.PostMessage(
        slackClient.config.ChannelId,
        slack.MsgOptionText(comment + "\n" + extraComment, false),
        slack.MsgOptionTS(ts),
				slack.MsgOptionDisableLinkUnfurl(),
    	)
			if err != nil {
				return err
			}
			continue
		}
		
		params := slack.UploadFileV2Parameters{
			Channel: slackClient.config.ChannelId,
			Filename: fmt.Sprintf("%s.png", detailShowInfo.ShowNumber),
			FileSize: len(detailShowInfo.ImageBuffer.Bytes()),
			Reader: bytes.NewReader(detailShowInfo.ImageBuffer.Bytes()),
			ThreadTimestamp: ts,
			InitialComment: comment,
		}
		_, err := slackClient.client.UploadFileV2(params)
		if err != nil {
			fmt.Printf("UPLOAD V2: %+v\n", err)
			return err
		}
		fmt.Printf("파일 업로드 완료 %s\n", params.Filename)
	}

	return nil
}

func (slackClient *SlackClient) sanitizeTitle(title string) string {
	title = strings.ReplaceAll(title, "<", "&lt;")
	title = strings.ReplaceAll(title, ">", "&gt;")

	return title
}

func (slackClient *SlackClient) mark(parentCtx context.Context, targetDate time.Time, showInfo models.DetailShowInfo) {
	now := time.Now()
	diff := targetDate.Sub(now)
	ttl := time.Hour * 24
	if diff > 0 {
		ttl += diff
	}

	ctx, cancel := context.WithTimeout(parentCtx, 10 * time.Second)
	defer cancel()

	slackClient.crawlTracker.MarkAsCrawled(ctx, showInfo.ShowNumber, ttl)
}

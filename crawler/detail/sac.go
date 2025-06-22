package crawlerdetail

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

type SacScraper struct {}

func NewSacScraper() *SacScraper {
	return &SacScraper{}
}

func (c *SacScraper) Scrape(url string, title string, showNumber string) (bytes.Buffer, error) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 60 * time.Second)
	defer cancel()
	
	var programText string
	err := chromedp.Run(
		ctx,
		chromedp.Navigate(url),
		chromedp.WaitReady(".cwa-tab"),
		chromedp.Click(`//a[text()='작품소개']`),
		chromedp.WaitReady(".cwa-tab-list > .ctl-sub.on"),
		chromedp.Text(".cwa-tab-list > .ctl-sub.on", &programText, chromedp.ByQuery),
	)
	if err != nil {
		return bytes.Buffer{}, err
	}
	if strings.TrimSpace(programText) == "" {
		return bytes.Buffer{}, nil
	}

	var imageBuf []byte
	err = chromedp.Run(
		ctx,
		chromedp.Screenshot(".cwa-tab-list > .ctl-sub.on", &imageBuf, chromedp.ByQuery),
	)
	if err != nil {
		return bytes.Buffer{}, err
	}

	fmt.Printf("ShowDetail crawl done : %s\n", title)

	webpBuffer, err := c.writeToBuffer(imageBuf, showNumber)
	if err != nil {
		return bytes.Buffer{}, err
	}

	return webpBuffer, nil
}

func (c *SacScraper) writeToBuffer(imageBuf []byte, showNumber string) (bytes.Buffer, error) {
	var buf bytes.Buffer
	_, err := buf.Write(imageBuf)
	if err != nil {
		return bytes.Buffer{}, err
	}

	fmt.Printf("저장 완료 %s\n", showNumber)
	return buf, nil
}
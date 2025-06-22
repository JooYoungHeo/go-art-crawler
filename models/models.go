package models

import (
	"bytes"
	"time"
)

type ArtCenterShowInfo struct {
	Url string
	Title string
	ShowNumber string
}

type ArtCenterDailySchedule struct {
	Date time.Time
	Shows []ArtCenterShowInfo
}

type DetailShowInfo struct {
	ArtCenterShowInfo
	ImageBuffer bytes.Buffer
}

type DailyShowInfo struct {
	Date time.Time
	Shows []DetailShowInfo
}

type MonthDates struct {
	Month int
	Dates []time.Time
}
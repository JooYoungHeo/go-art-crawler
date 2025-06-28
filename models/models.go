package models

import (
	"time"
)

type ArtCenterShowInfo struct {
	Url string
	Title string
	ShowNumber string
	Tag string
}

type ArtCenterDailySchedule struct {
	Date time.Time
	Shows []ArtCenterShowInfo
}

type DailyShowInfo struct {
	Date time.Time
	Shows []ArtCenterShowInfo
}

type MonthDates struct {
	Month int
	Dates []time.Time
}

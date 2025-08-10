package util

import "time"

var kst *time.Location

func init() {
	var err error
	kst, err = time.LoadLocation("Asia/Seoul")
	if err != nil {
		panic(err)
	}
}

func NowKST() time.Time {
	return time.Now().In(kst)
}
package common

import (
	"strconv"
	"time"
)

func CurrentTimeEpoch() string {
	now := time.Now()

	return strconv.FormatInt(now.Unix(), 10)
}

func TimeIsInThePast(date time.Time) bool {
	var nowDate = time.Now()

	// validate that date provided is not after today
	if date.After(nowDate) {
		return false
	}
	return true
}

func ParseTime(date string) (time.Time, error) {
	// return parameters
	// string - date in string format
	// error - error with the input

	var itemDate time.Time
	var nowDate = time.Now()
	var err error
	if len(date) == 0 {
		// no date passed, so return current date
		return nowDate, nil
	}
	itemDate, err = time.Parse("2006-01-02", date)
	if err != nil {
		itemDate, err = time.Parse("20060102", date)
		if err != nil {
			itemDate, err = time.Parse("2006/01/02", date)
			if err != nil {
				return nowDate, err
			}
		}
	}

	return itemDate, err
}

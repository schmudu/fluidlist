package common

import (
	"strconv"
	"time"
)

// CurrentTimeEpoch returns the current Unix timestamp in seconds as a decimal string.
func CurrentTimeEpoch() string {
	now := time.Now()

	return strconv.FormatInt(now.Unix(), 10)
}

// TimeIsInThePast reports whether date is not after the current time.
func TimeIsInThePast(date time.Time) bool {
	var nowDate = time.Now()

	// validate that date provided is not after today
	if date.After(nowDate) {
		return false
	}
	return true
}

// ParseTime parses date in YYYY-MM-DD, YYYYMMDD, or YYYY/MM/DD format, defaulting to the current time if empty.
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

package common

import (
	"time"
)

// ParseTime parses date in YYYY-MM-DD, YYYYMMDD, or YYYY/MM/DD format, defaulting to the current time if empty.
func ParseTime(date string) (time.Time, error) {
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

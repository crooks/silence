package main

import (
	"errors"
	"fmt"
	"gitlab/silence/config"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	humanDateFmt string = "2006-01-02 15:04:05"
)

var (
	errInvalidTimestamp error = errors.New("invalid timestamp")
)

type expireParams struct {
	startDateTime time.Time
}

// newExpireParams creates a new instance of expireParams
func newExpireParams(startDateTime string) (*expireParams, error) {
	sdt, err := time.Parse(humanDateFmt, startDateTime)
	if err != nil {
		return nil, err
	}
	return &expireParams{
		startDateTime: sdt,
	}, nil
}

// tsToInts converts a timestamp of format "hh:mm" to two integers
func tsToInts(timeStamp string) (h, m int, err error) {
	// The expireTime string should always be "hh:mm"
	if len(timeStamp) != 5 {
		err = errInvalidTimestamp
		return
	}
	hm := strings.Split(timeStamp, ":")
	// A failure here indicates more or less than a single colon
	if len(hm) != 2 {
		err = errInvalidTimestamp
		return
	}
	// Convert the hour string to an int
	h, err = strconv.Atoi(hm[0])
	if err != nil {
		return
	}
	if h < 0 || h > 23 {
		err = errInvalidTimestamp
		return
	}
	// Convert the minute string to an int
	m, err = strconv.Atoi(hm[1])
	if err != nil {
		return
	}
	if m < 0 || m > 59 {
		err = errInvalidTimestamp
		return
	}
	return
}

func (ep *expireParams) nextDay(expireTime string, expireDays int) (expireDateTime time.Time, err error) {
	h, m, err := tsToInts(expireTime)
	if err != nil {
		return
	}
	// The next day will always be the start date + (n * 24) hours
	plus24 := ep.startDateTime.Add(time.Hour * 24 * time.Duration(expireDays))
	yyyy, mm, dd := plus24.Date()
	// Override the plus24 Hours and Minutes with the defined expiry Hours and Minutes
	expireDateTime = time.Date(yyyy, mm, dd, h, m, 0, 0, plus24.Location())
	// If expireDays is 0 then it's possible for the expiry to be in the past.  In this event, we add a day.
	if expireDateTime.Before(ep.startDateTime) {
		expireDateTime = expireDateTime.Add(time.Hour * 24)
	}
	return
}

// addDuration takes a time.Time object and adds a duration string (E.g. 25h15m)
func (ep *expireParams) addDuration(duration string, weekday bool) (future time.Time, err error) {
	d, err := time.ParseDuration(duration)
	if err != nil {
		return
	}
	future = ep.startDateTime.Add(d)
	if weekday {
		future = skipWeekend(future)
	}
	return
}

// skipWeekend takes a time.Time and checks if it falls on a Satuday or Sunday.
// If it does, it returns the following Monday's date (with the same time).
func skipWeekend(t time.Time) (wd time.Time) {
	weekday := int(t.Weekday())
	if weekday == 6 {
		// The morning is a Saturday, advance by 48 hours
		wd = t.Add(time.Hour * 48)
	} else if weekday == 0 {
		// The morning is a Sunday, advance by 24 hours
		wd = t.Add(time.Hour * 24)
	} else {
		// Do nothing.  The next day doesn't fall on a weekend.
		wd = t
	}
	return
}

func (ep *expireParams) nextWeekday(expireTime string, expireDays int) (nwd time.Time, err error) {
	nd, err := ep.nextDay(expireTime, expireDays)
	if err != nil {
		return
	}
	nwd = skipWeekend(nd)
	return
}

func flagHandler(flags *config.Flags) (expire time.Time, err error) {
	if flags.StartTime == "" {
		now := time.Now().UTC()
		flags.StartTime = now.Format(humanDateFmt)
	}
	ep, err := newExpireParams(flags.StartTime)
	if err != nil {
		err = fmt.Errorf("failed to initiate expiry object: %v", err)
		return
	}
	if flags.Duration != "" {
		expire, err = ep.addDuration(flags.Duration, flags.Weekday)
		if err != nil {
			err = fmt.Errorf("failed to parse duration: %v", err)
			return
		}
	} else if flags.Weekday {
		expire, err = ep.nextWeekday(flags.ExpireTime, flags.ExpireDays)
		if err != nil {
			err = fmt.Errorf("failed to generate Next Weekday: %v", err)
			return
		}
	} else {
		expire, err = ep.nextDay(flags.ExpireTime, flags.ExpireDays)
		if err != nil {
			err = fmt.Errorf("failed to generate Next Day: %v", err)
			return
		}
	}
	return
}

func main() {
	flags := config.ParseFlags()
	expire, err := flagHandler(flags)
	if err != nil {
		log.Print(err)
		os.Exit(1)
	}
	fmt.Println(expire.Format(time.RFC3339))
}

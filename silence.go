package main

import (
	"errors"
	"fmt"
	"gitlab/silence/config"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	humanDateFmt string = "2006-01-02 15:04:05"
)

var (
	flags               *config.Flags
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

func (ep *expireParams) nextDay(expireTime string, expireDays int) (expireDateTime time.Time, err error) {
	// The expireTime string should always be "hh:mm"
	if len(expireTime) != 5 {
		err = errInvalidTimestamp
		return
	}
	hm := strings.Split(expireTime, ":")
	// A failure here indicates more or less than a single colon
	if len(hm) != 2 {
		err = errInvalidTimestamp
		return
	}
	// Convert the hour string to an int
	var h int
	h, err = strconv.Atoi(hm[0])
	if err != nil {
		return
	}
	if h < 0 || h > 23 {
		err = errInvalidTimestamp
		return
	}
	// Convert the minute string to an int
	var m int
	m, err = strconv.Atoi(hm[1])
	if err != nil {
		return
	}
	if m < 0 || m > 59 {
		err = errInvalidTimestamp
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

func flagHandler() {
	flags = config.ParseFlags()
	if flags.StartTime == "" {
		now := time.Now().UTC()
		flags.StartTime = now.Format(humanDateFmt)
	}
	ep, err := newExpireParams(flags.StartTime)
	if err != nil {
		fmt.Printf("Failed to initiate expiry object: %v", err)
		os.Exit(1)
	}
	if flags.Duration != "" {
		expire, err := ep.addDuration(flags.Duration, flags.Weekday)
		if err != nil {
			fmt.Printf("Failed to parse duration: %v", err)
			os.Exit(1)
		}
		fmt.Println(expire.Format(time.RFC3339))
	} else if flags.Weekday {
		nwd, err := ep.nextWeekday(flags.ExpireTime, flags.ExpireDays)
		if err != nil {
			fmt.Printf("Failed to generate Next Weekday: %v", err)
			os.Exit(1)
		}
		fmt.Println(nwd.Format(time.RFC3339))
	} else {
		nd, err := ep.nextDay(flags.ExpireTime, flags.ExpireDays)
		if err != nil {
			fmt.Printf("Failed to generate Next Day: %v", err)
			os.Exit(1)
		}
		fmt.Println(nd.Format(time.RFC3339))
	}
}

func main() {
	flagHandler()
}

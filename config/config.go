package config

import (
	"flag"
)

type Flags struct {
	StartTime  string
	ExpireTime string
	ExpireDays int
	Weekday    bool
	Duration   string
}

// parseFlags processes arguments passed on the command line in the format
// standard format: --foo=bar
func ParseFlags() *Flags {
	f := new(Flags)
	flag.StringVar(&f.ExpireTime, "expire", "10:00", "Time to expire the silence E.g. 09:00")
	flag.IntVar(&f.ExpireDays, "days", 1, "How many days to silence for")
	flag.StringVar(&f.StartTime, "start", "", "Define a begin time (default: now)")
	flag.BoolVar(&f.Weekday, "weekday", false, "Use next weekday instead of next day")
	flag.StringVar(&f.Duration, "duration", "", "Specify a duration.  E.g. 1h30m")
	flag.Parse()
	return f
}

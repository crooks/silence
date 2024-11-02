package config

import (
	"flag"
)

type Flags struct {
	ExpireTime string
}

// parseFlags processes arguments passed on the command line in the format
// standard format: --foo=bar
func ParseFlags() *Flags {
	f := new(Flags)
	flag.StringVar(&f.ExpireTime, "expire", "10:00", "Time to unexpire the silence E.g. 09:00.")
	flag.Parse()
	return f
}

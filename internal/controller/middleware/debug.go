package middleware

import (
	"flag"
)

var isDebugMode bool

func init() {
	flag.BoolVar(&isDebugMode, "is-debug-mode", false, "Disable auth and role checks (DEV ONLY)")
	flag.Parse()
}

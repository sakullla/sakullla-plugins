package main

import (
	"context"
	"fmt"
	"os"

	ratelimit "github.com/sakullla/sakullla-plugins/plugins/rate-limit"
)

func main() {
	if err := ratelimit.RunEntrypoint(context.Background(), os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "rate-limit:", err)
		os.Exit(1)
	}
}

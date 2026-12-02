package main

import (
	"context"
	"os"

	"github.com/gi8lino/submux/internal/cli"
)

// Version is the version string injected by the release build.
var Version = "dev"

// main executes the submux CLI.
func main() {
	if err := cli.Run(context.Background(), os.Args[1:], Version, os.Stdout, os.Stderr, os.Getenv); err != nil {
		os.Exit(1)
	}
}

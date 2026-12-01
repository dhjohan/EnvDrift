package main

import (
	"os"

	"github.com/envdrift/envdrift/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}

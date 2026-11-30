// Command envdrift compares how four pinned dotenv implementations parse and
// resolve the same file, exposing configuration drift before deployment.
package main

import (
	"os"

	"github.com/envdrift/envdrift/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}

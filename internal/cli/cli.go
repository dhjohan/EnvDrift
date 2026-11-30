// Package cli implements the envdrift command-line interface.
package cli

import (
	"fmt"
	"io"

	"github.com/envdrift/envdrift/internal/version"
	"github.com/envdrift/envdrift/profiles"
)

// Exit codes follow the frozen precedence contract:
//
//	2  execution, CLI, I/O, configuration, or internal error
//	-> 3 incomplete or uncertified analysis
//	-> 1 non-ignored drift
//	-> 4 every selected reader rejected the input
//	-> 0 complete comparison with no non-ignored drift
const (
	ExitOK          = 0
	ExitDrift       = 1
	ExitError       = 2
	ExitIncomplete  = 3
	ExitAllRejected = 4
)

const usage = `envdrift - compare how four pinned dotenv implementations parse the same file

Usage:
  envdrift check <file|-> [flags]   compare certified profiles for one env file
  envdrift profiles                 list certified profiles and pinned upstream versions
  envdrift version                  print the EnvDrift version
  envdrift help                     show this help

Phase 0 skeleton: the analysis engine is not implemented yet, so
"envdrift check" reports incomplete analysis (exit 3).
`

// Run executes the CLI with args (excluding the program name) and returns
// the process exit code. stdout carries only report output; diagnostics go
// to stderr.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return ExitError
	}
	switch args[0] {
	case "version":
		fmt.Fprintf(stdout, "envdrift version %s\n", version.Version)
		return ExitOK
	case "profiles":
		return runProfiles(stdout, stderr)
	case "check":
		return runCheck(args[1:], stderr)
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return ExitOK
	default:
		fmt.Fprintf(stderr, "envdrift: unknown command %q\n\n%s", args[0], usage)
		return ExitError
	}
}

func runProfiles(stdout, stderr io.Writer) int {
	m, err := profiles.Load()
	if err != nil {
		fmt.Fprintf(stderr, "envdrift: %v\n", err)
		return ExitError
	}
	for _, p := range m.Profiles {
		fmt.Fprintf(stdout, "%-14s %-42s %-9s @ %s (%s)\n",
			p.ID, p.Upstream.Repository, p.Upstream.Release, p.Upstream.Commit[:12], p.License.SPDX)
	}
	return ExitOK
}

func runCheck(args []string, stderr io.Writer) int {
	if len(args) != 1 || args[0] == "" {
		fmt.Fprintln(stderr, "envdrift: usage: envdrift check <file|->")
		return ExitError
	}
	fmt.Fprintln(stderr, "envdrift: analysis engine not implemented yet (Phase 0 skeleton); analysis incomplete")
	return ExitIncomplete
}

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	composedotenv "github.com/compose-spec/compose-go/v2/dotenv"
	kvfile "github.com/docker/cli/pkg/kvfile"
)

type valueState struct {
	State string  `json:"state"`
	Value *string `json:"value,omitempty"`
}

type outcome struct {
	Accepted bool                  `json:"accepted"`
	Error    string                `json:"error,omitempty"`
	Values   map[string]valueState `json:"values"`
}

func mkState(v string) valueState {
	if v == "" {
		return valueState{State: "empty", Value: &v}
	}
	return valueState{State: "string", Value: &v}
}

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: goracle <docker-cli|compose> <fixture-file> <base-env.json>")
		os.Exit(2)
	}
	profile, fixturePath, baseEnvPath := os.Args[1], os.Args[2], os.Args[3]

	data, err := os.ReadFile(fixturePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "goracle: read fixture: %v\n", err)
		os.Exit(2)
	}
	rawBase, err := os.ReadFile(baseEnvPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "goracle: read base env: %v\n", err)
		os.Exit(2)
	}
	base := map[string]string{}
	if err := json.Unmarshal(rawBase, &base); err != nil {
		fmt.Fprintf(os.Stderr, "goracle: parse base env: %v\n", err)
		os.Exit(2)
	}
	lookup := func(key string) (string, bool) {
		v, ok := base[key]
		return v, ok
	}

	out := outcome{Values: map[string]valueState{}}
	switch profile {
	case "docker-cli":
		lines, err := kvfile.ParseFromReader(bytes.NewReader(data), lookup)
		if err != nil {
			out.Error = err.Error()
			break
		}
		out.Accepted = true
		for _, line := range lines {
			k, v, _ := strings.Cut(line, "=")
			out.Values[k] = mkState(v)
		}
	case "compose":
		m, err := composedotenv.ParseWithLookup(bytes.NewReader(data), lookup)
		if err != nil {
			out.Error = err.Error()
			break
		}
		out.Accepted = true
		for k, v := range m {
			out.Values[k] = mkState(v)
		}
	default:
		fmt.Fprintf(os.Stderr, "goracle: unknown profile %q\n", profile)
		os.Exit(2)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(out); err != nil {
		fmt.Fprintf(os.Stderr, "goracle: encode: %v\n", err)
		os.Exit(2)
	}
}

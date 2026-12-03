package version

import (
	"runtime/debug"
	"strings"
)

const Default = "0.1.0-dev"

var Version = Default

func Current() string {
	return resolve(Version, buildVersion())
}

func resolve(injected, built string) string {
	if injected != "" && injected != Default {
		return injected
	}
	if tag, ok := strings.CutPrefix(built, "v"); ok && isNumeric(tag) {
		return tag
	}
	return Default
}

func isNumeric(s string) bool {
	return s != "" && s[0] >= '0' && s[0] <= '9'
}

func buildVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	return info.Main.Version
}

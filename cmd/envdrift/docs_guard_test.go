package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

var (
	probeCallSH = regexp.MustCompile(`probe "([^"]+)"`)
	passEchoSH  = regexp.MustCompile(`echo "verify PASS: ([^"]+)"`)
	probeCallPS = regexp.MustCompile(`Prove "([^"]+)"`)
	passEchoPS  = regexp.MustCompile(`Pass "([^"]+)"`)
	exitSuffix  = regexp.MustCompile(` \(exit [^)]*\)$`)
)

func probeNames(t *testing.T, path string, patterns ...*regexp.Regexp) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	var names []string
	for _, re := range patterns {
		for _, m := range re.FindAllStringSubmatch(string(data), -1) {
			name := exitSuffix.ReplaceAllString(m[1], "")
			if strings.HasPrefix(name, "$") {
				continue
			}
			if !seen[name] {
				seen[name] = true
				names = append(names, name)
			}
		}
	}
	sort.Strings(names)
	return names
}

func featureMapProbeNames(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cells := strings.Split(line, "|")
		last := ""
		for i := len(cells) - 1; i >= 0; i-- {
			if c := strings.TrimSpace(cells[i]); c != "" {
				last = c
				break
			}
		}
		if len(last) > 2 && strings.HasPrefix(last, "`") && strings.HasSuffix(last, "`") {
			names = append(names, strings.Trim(last, "`"))
		}
	}
	sort.Strings(names)
	return names
}

func TestFeatureMapRowsMatchVerifyProbes(t *testing.T) {
	root := moduleRoot(t)
	sh := probeNames(t, filepath.Join(root, "scripts", "verify.sh"), probeCallSH, passEchoSH)
	ps1 := probeNames(t, filepath.Join(root, "scripts", "verify.ps1"), probeCallPS, passEchoPS)
	fmap := featureMapProbeNames(t, filepath.Join(root, "docs", "feature-map.md"))
	if len(sh) == 0 {
		t.Fatal("no probes extracted from scripts/verify.sh; extraction is broken")
	}
	if !slices.Equal(sh, ps1) {
		t.Errorf("verify.sh and verify.ps1 probe sets differ (sh-only=%v ps1-only=%v)", diffNames(sh, ps1), diffNames(ps1, sh))
	}
	if !slices.Equal(sh, fmap) {
		t.Errorf("docs/feature-map.md rows differ from verify probes (probes-only=%v map-only=%v)", diffNames(sh, fmap), diffNames(fmap, sh))
	}
}

func diffNames(a, b []string) []string {
	var out []string
	for _, x := range a {
		if !slices.Contains(b, x) {
			out = append(out, x)
		}
	}
	return out
}

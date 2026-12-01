package pythondotenv

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/envdrift/envdrift/internal/core"
)

var _ core.Profile = New()

func runParse(t *testing.T, input string) map[string]core.Value {
	t.Helper()
	res := New().Run([]byte(input), nil)
	if !res.Accepted {
		t.Fatalf("parse failed: %+v", res)
	}
	return res.Values
}

func TestBasicAndDuplicates(t *testing.T) {
	v := runParse(t, "A=1\nA=2\nB=x\n")
	if v["A"].Value != "2" || v["B"].Value != "x" {
		t.Fatalf("values = %v", v)
	}
}

func TestBareKeyIsNullNotMissing(t *testing.T) {
	v := runParse(t, "BARE\n")
	if len(v) != 1 || v["BARE"].State != core.StateNull {
		t.Fatalf("values = %v, want BARE null", v)
	}
}

func TestEmptyValue(t *testing.T) {
	v := runParse(t, "KEY=\n")
	if v["KEY"].State != core.StateEmpty {
		t.Fatalf("KEY = %+v, want empty", v["KEY"])
	}
}

func TestEmptyValueWithInlineComment(t *testing.T) {
	v := runParse(t, "KEY= # comment\n")
	if v["KEY"].State != core.StateEmpty {
		t.Fatalf("KEY = %+v, want empty", v["KEY"])
	}
	v2 := runParse(t, "KEY=#novalue\n")
	if v2["KEY"].Value != "#novalue" {
		t.Fatalf("KEY = %+v, want literal #novalue", v2["KEY"])
	}
}

func TestQuotedValuesAndEscapes(t *testing.T) {
	v := runParse(t, "A=\"say \\\"hi\\\"\"\nB='it\\'s'\n")
	if v["A"].Value != `say "hi"` {
		t.Fatalf("A = %q", v["A"].Value)
	}
	if v["B"].Value != "it's" {
		t.Fatalf("B = %q", v["B"].Value)
	}
}

func TestDoubleQuoteEscapeDecoding(t *testing.T) {
	v := runParse(t, "A=\"line1\\nline2\"\nB=line1\\nline2\n")
	if v["A"].Value != "line1\nline2" {
		t.Fatalf("A = %q", v["A"].Value)
	}
	if v["B"].Value != `line1\nline2` {
		t.Fatalf("B = %q (unquoted must not decode)", v["B"].Value)
	}
}

func TestMultilineDoubleQuoted(t *testing.T) {
	v := runParse(t, "KEY=\"line1\nline2\"\n")
	if v["KEY"].Value != "line1\nline2" {
		t.Fatalf("KEY = %q", v["KEY"].Value)
	}
}

func TestUnterminatedQuoteIsErrorBinding(t *testing.T) {
	v := runParse(t, "KEY=\"unterminated\n")
	if len(v) != 0 {
		t.Fatalf("values = %v, want empty", v)
	}
}

func TestMultilineUnterminatedRecovery(t *testing.T) {
	v := runParse(t, "KEY=\"line1\nline2\n")
	if len(v) != 1 || v["line2"].State != core.StateNull {
		t.Fatalf("values = %v, want only line2 null", v)
	}
}

func TestInlineComments(t *testing.T) {
	v := runParse(t, "A=value # comment\nB=val#ue\nC=\"a#b\"\n")
	if v["A"].Value != "value" || v["B"].Value != "val#ue" || v["C"].Value != "a#b" {
		t.Fatalf("values = %v", v)
	}
}

func TestExportPrefix(t *testing.T) {
	v := runParse(t, "export KEY=value\n")
	if v["KEY"].Value != "value" {
		t.Fatalf("values = %v", v)
	}
}

func TestBOMStripped(t *testing.T) {
	v := runParse(t, "\ufeffKEY=value\n")
	if v["KEY"].Value != "value" {
		t.Fatalf("values = %v", v)
	}
}

func TestCRLFAndCR(t *testing.T) {
	v := runParse(t, "A=1\r\nB=2\rC=3")
	if v["A"].Value != "1" || v["B"].Value != "2" || v["C"].Value != "3" {
		t.Fatalf("values = %v", v)
	}
}

func TestQuotedKey(t *testing.T) {
	v := runParse(t, "\"KEY\"=value\n")
	if v["\"KEY\""].Value != "value" {
		t.Fatalf("values = %v", v)
	}
	v2 := runParse(t, "'KEY'=value\n")
	if v2["KEY"].Value != "value" {
		t.Fatalf("single-quoted key = %v", v2)
	}
}

func TestInvalidLinesSkipped(t *testing.T) {
	v := runParse(t, "=value\nKEY NAME=x\nKE\tY=z\nKEY: value\n")
	if len(v) != 0 {
		t.Fatalf("values = %v, want empty", v)
	}
}

func TestInvalidUTF8Rejected(t *testing.T) {
	res := New().Run([]byte("KEY=va\xfflue\n"), nil)
	if res.Accepted {
		t.Fatal("invalid UTF-8 must be rejected")
	}
	if !strings.Contains(res.Diagnostic, "UnicodeDecodeError") {
		t.Fatalf("diagnostic = %q", res.Diagnostic)
	}
}

func TestInterpolation(t *testing.T) {
	base := map[string]string{"VAR": "base-var", "EMPTY": "", "OTHER": "other-val"}
	res := New().Run([]byte("A=$VAR\nB=${VAR}\nC=${UNDEFINED_VAR}\nD=${VAR:-default}\nE=${UNDEFINED:-def}\nF=${EMPTY:-def}\n"), base)
	v := res.Values
	if v["A"].Value != "$VAR" {
		t.Fatalf("A = %q (no bare $VAR expansion)", v["A"].Value)
	}
	if v["B"].Value != "base-var" || v["D"].Value != "base-var" {
		t.Fatalf("B/D = %q/%q", v["B"].Value, v["D"].Value)
	}
	if v["C"].Value != "" || v["C"].State != core.StateEmpty {
		t.Fatalf("C = %+v, want empty for undefined", v["C"])
	}
	if v["E"].Value != "def" {
		t.Fatalf("E = %q", v["E"].Value)
	}
	if v["F"].State != core.StateEmpty {
		t.Fatalf("F = %+v, empty base env beats default", v["F"])
	}
}

func TestInterpolationPreviouslyParsedPrecedence(t *testing.T) {
	base := map[string]string{"A": "from-base"}
	res := New().Run([]byte("A=from-file\nB=${A}\n"), base)
	if res.Values["B"].Value != "from-file" {
		t.Fatalf("B = %q, previously parsed values override base env", res.Values["B"].Value)
	}
}

func TestInterpolationNullReferenceYieldsEmpty(t *testing.T) {
	base := map[string]string{"A": "from-base"}
	res := New().Run([]byte("A\nB=${A}\n"), base)
	if res.Values["B"].Value != "" {
		t.Fatalf("B = %q, null reference must yield empty", res.Values["B"].Value)
	}
}

func TestInterpolationNestedDefault(t *testing.T) {
	base := map[string]string{"VAR": "base-var", "OTHER": "other-val"}
	res := New().Run([]byte("A=${VAR:-${OTHER}}\n"), base)
	if res.Values["A"].Value != "base-var}" {
		t.Fatalf("A = %q", res.Values["A"].Value)
	}
}

func TestInterpolationEscapes(t *testing.T) {
	base := map[string]string{"VAR": "base-var"}
	res := New().Run([]byte("A=$$\nB=\\$VAR\nC=$${VAR}\n"), base)
	if res.Values["A"].Value != "$$" || res.Values["B"].Value != "\\$VAR" || res.Values["C"].Value != "$base-var" {
		t.Fatalf("values = %v", res.Values)
	}
}

type seededRecord struct {
	Name     string                 `json:"name"`
	Content  string                 `json:"content_b64"`
	Accepted bool                   `json:"accepted"`
	Values   map[string]seededValue `json:"values"`
}

type seededValue struct {
	State string  `json:"state"`
	Value *string `json:"value"`
}

func TestSeededDifferentialAgainstPythonOracle(t *testing.T) {
	path := filepath.Join("..", "..", "..", "fixtures", "differential", "python-seeded.jsonl")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read seeded corpus: %v", err)
	}
	baseData, err := os.ReadFile(filepath.Join("..", "..", "..", "fixtures", "base-env.json"))
	if err != nil {
		t.Fatal(err)
	}
	var baseEnv map[string]string
	if err := json.Unmarshal(baseData, &baseEnv); err != nil {
		t.Fatal(err)
	}
	records := 0
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var rec seededRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("bad record: %v", err)
		}
		t.Run(rec.Name, func(t *testing.T) {
			raw, err := base64.StdEncoding.DecodeString(rec.Content)
			if err != nil {
				t.Fatal(err)
			}
			got := New().Run(raw, baseEnv)
			if got.Accepted != rec.Accepted {
				t.Fatalf("accepted = %v, oracle %v", got.Accepted, rec.Accepted)
			}
			if len(got.Values) != len(rec.Values) {
				t.Fatalf("key count = %d, oracle %d; input %q; got %v oracle %v", len(got.Values), len(rec.Values), raw, got.Values, rec.Values)
			}
			for k, ov := range rec.Values {
				gv, ok := got.Values[k]
				if !ok {
					t.Errorf("key %q missing; input %q", k, raw)
					continue
				}
				if string(gv.State) != ov.State {
					t.Errorf("key %q state = %q, oracle %q; input %q", k, gv.State, ov.State, raw)
				}
				want := ""
				if ov.Value != nil {
					want = *ov.Value
				}
				if gv.State != "null" && gv.Value != want {
					t.Errorf("key %q value = %q, oracle %q; input %q", k, gv.Value, want, raw)
				}
			}
		})
		records++
	}
	if records != 200 {
		t.Fatalf("records = %d, want 200", records)
	}
}

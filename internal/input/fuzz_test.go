package input

import (
	"os"
	"path/filepath"
	"testing"
)

func FuzzLoadBaseEnvNeverPanics(f *testing.F) {
	seeds := []string{
		`{"A":"x"}`,
		`{"A":null}`,
		`null`,
		`["A"]`,
		`{"":"x"}`,
		`{"A=B":"x"}`,
		`{"A":"x"}`,
		`{`,
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, content string) {
		p := filepath.Join(t.TempDir(), "base.json")
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		env, err := LoadBaseEnv(p)
		if err != nil {
			var inputErr *Error
			if !asError(err, &inputErr) {
				t.Fatalf("error is not a typed input error: %T %v", err, err)
			}
			if inputErr.Kind != KindConfig && inputErr.Kind != KindIO {
				t.Fatalf("unexpected error kind %v for %q", inputErr.Kind, content)
			}
			return
		}
		if env == nil {
			t.Fatalf("nil env without error on %q", content)
		}
	})
}

func asError(err error, target **Error) bool {
	for err != nil {
		if e, ok := err.(*Error); ok {
			*target = e
			return true
		}
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}

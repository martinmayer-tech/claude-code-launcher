package repos

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func envOf(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestReq001RootsPrecedence(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		cfg  Config
		want []string
	}{
		{"env wins", map[string]string{"CCL_ROOTS": "/a:/b"}, Config{Roots: []string{"/c"}}, []string{"/a", "/b"}},
		{"config next", map[string]string{"CCL_ROOTS": ""}, Config{Roots: []string{"/c"}}, []string{"/c"}},
		{"default last", nil, Config{}, []string{"/h/d"}},
		{"empty entries drop", map[string]string{"CCL_ROOTS": ":/a::"}, Config{}, []string{"/a"}},
		{"only separators fall through", map[string]string{"CCL_ROOTS": "::"}, Config{Roots: []string{"/c"}}, []string{"/c"}},
		{"tilde expands", map[string]string{"CCL_ROOTS": "~/x:~"}, Config{}, []string{"/h/x", "/h"}},
		{"config tilde expands", nil, Config{Roots: []string{"~/y"}}, []string{"/h/y"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Roots(c.cfg, envOf(c.env), "/h")
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestReq001ConfigPath(t *testing.T) {
	if got := ConfigPath("/h"); got != "/h/.ccl/repos.json" {
		t.Fatalf("got %q", got)
	}
}

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "repos.json")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReq001LoadMissingFile(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "none.json"))
	if err != nil || len(cfg.Roots) != 0 || len(cfg.Aliases) != 0 {
		t.Fatalf("cfg %+v, err %v", cfg, err)
	}
}

func TestReq001LoadValid(t *testing.T) {
	p := writeConfig(t, `{"schemaVersion":1,"roots":["/r"],"aliases":{"cat":"/r/catalogue"}}`)
	cfg, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg.Roots, []string{"/r"}) || cfg.Aliases["cat"] != "/r/catalogue" {
		t.Fatalf("cfg %+v", cfg)
	}
}

func TestReq001LoadErrorsNameTheFile(t *testing.T) {
	bad := map[string]string{
		"bad json":       `{`,
		"bad version":    `{"schemaVersion":2}`,
		"no version":     `{}`,
		"bad alias name": `{"schemaVersion":1,"aliases":{"a/b":"/x"}}`,
		"relative alias": `{"schemaVersion":1,"aliases":{"a":"rel"}}`,
		"relative root":  `{"schemaVersion":1,"roots":["rel"]}`,
	}
	for name, body := range bad {
		t.Run(name, func(t *testing.T) {
			p := writeConfig(t, body)
			_, err := Load(p)
			if err == nil || !strings.Contains(err.Error(), p) {
				t.Fatalf("err %v does not name %s", err, p)
			}
		})
	}
}

func TestReq001LoadUnreadableFile(t *testing.T) {
	dir := t.TempDir()
	if _, err := Load(dir); err == nil {
		t.Fatal("reading a folder must fail")
	}
}

func TestReq003ValidName(t *testing.T) {
	ok := []string{"a", "app-web", "a.b_c-1", ".hidden", "a..b", strings.Repeat("a", 255)}
	bad := []string{"", "a/b", ".", "..", "a b", "é", strings.Repeat("a", 256), "a\n"}
	for _, s := range ok {
		if !ValidName(s) {
			t.Errorf("%q should be valid", s)
		}
	}
	for _, s := range bad {
		if ValidName(s) {
			t.Errorf("%q should be invalid", s)
		}
	}
}

package repos

import (
	"errors"
	"strings"
	"testing"
)

func list(pairs ...string) []Repo {
	var out []Repo
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, Repo{Name: pairs[i], Path: pairs[i+1]})
	}
	return out
}

func TestReq003ExactBeatsPrefix(t *testing.T) {
	got, err := Resolve(list("app", "/r/app", "app-web", "/r/app-web"), "app")
	if err != nil || got.Path != "/r/app" {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestReq003UniquePrefix(t *testing.T) {
	got, err := Resolve(list("catalogue", "/r/catalogue", "launcher", "/r/launcher"), "cat")
	if err != nil || got.Name != "catalogue" {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestReq003AmbiguousPrefix(t *testing.T) {
	_, err := Resolve(list("app-api", "/r/app-api", "app-web", "/r/app-web"), "app")
	var amb *AmbiguousError
	if !errors.As(err, &amb) {
		t.Fatalf("err %v is not ambiguous", err)
	}
	if len(amb.Candidates) != 2 {
		t.Fatalf("candidates %v", amb.Candidates)
	}
	msg := err.Error()
	for _, want := range []string{"app-api", "/r/app-api", "app-web", "/r/app-web", `"app"`} {
		if !strings.Contains(msg, want) {
			t.Errorf("message %q lacks %q", msg, want)
		}
	}
}

func TestReq003SameNameTwoPathsIsAmbiguous(t *testing.T) {
	_, err := Resolve(list("app", "/a/app", "app", "/b/app", "app-web", "/a/app-web"), "app")
	var amb *AmbiguousError
	if !errors.As(err, &amb) || len(amb.Candidates) != 2 {
		t.Fatalf("err %v", err)
	}
}

func TestReq003SamePathSeenTwiceResolves(t *testing.T) {
	got, err := Resolve(list("app", "/a/app", "app", "/a/app"), "app")
	if err != nil || got.Path != "/a/app" {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestReq003NotFound(t *testing.T) {
	_, err := Resolve(list("app", "/r/app"), "zzz")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err %v", err)
	}
	_, err = Resolve(nil, "app")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("empty list: err %v", err)
	}
}

func TestReq003InvalidName(t *testing.T) {
	for _, q := range []string{"", "../x", "a/b", "..", ".", "a b", strings.Repeat("a", 256)} {
		_, err := Resolve(list("app", "/r/app"), q)
		if !errors.Is(err, ErrInvalidName) {
			t.Errorf("query %q: err %v", q, err)
		}
	}
}

func TestReq003CaseSensitive(t *testing.T) {
	_, err := Resolve(list("App", "/r/App"), "app")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err %v", err)
	}
}

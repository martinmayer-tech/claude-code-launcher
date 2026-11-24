package repos

import (
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrInvalidName means the query fails the name rule.
	ErrInvalidName = errors.New("invalid repo name")
	// ErrNotFound means no repo matches the query.
	ErrNotFound = errors.New("no repo matches")
)

// AmbiguousError means the query matches more than one distinct repo path.
type AmbiguousError struct {
	Query      string
	Candidates []Repo
}

func (e *AmbiguousError) Error() string {
	parts := make([]string, len(e.Candidates))
	for i, c := range e.Candidates {
		parts[i] = c.Name + " (" + c.Path + ")"
	}
	return fmt.Sprintf("%q is ambiguous. Candidates: %s", e.Query, strings.Join(parts, ", "))
}

// Resolve returns the one repo that query names. An exact name wins. If no
// name matches exactly, a prefix that matches one distinct path wins. Resolve
// never guesses: an ambiguous query returns an *AmbiguousError.
func Resolve(repos []Repo, query string) (Repo, error) {
	if !ValidName(query) {
		return Repo{}, fmt.Errorf("%w: %q", ErrInvalidName, query)
	}
	set := pick(repos, func(name string) bool { return name == query })
	if len(set) == 0 {
		set = pick(repos, func(name string) bool { return strings.HasPrefix(name, query) })
	}
	switch len(set) {
	case 0:
		return Repo{}, fmt.Errorf("%w %q", ErrNotFound, query)
	case 1:
		return set[0], nil
	}
	return Repo{}, &AmbiguousError{Query: query, Candidates: set}
}

// pick returns the repos whose name passes keep, one for each distinct path.
func pick(repos []Repo, keep func(name string) bool) []Repo {
	seen := map[string]bool{}
	var out []Repo
	for _, r := range repos {
		if keep(r.Name) && !seen[r.Path] {
			seen[r.Path] = true
			out = append(out, r)
		}
	}
	return out
}

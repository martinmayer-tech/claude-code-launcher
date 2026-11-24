// Package repos owns the repo config, scans the roots for git repos, and
// resolves a short name to exactly one repo.
package repos

import "regexp"

// maxNameLen is the longest name the catalogue accepts.
const maxNameLen = 255

var nameRule = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// ValidName reports whether s is a legal repo name. It matches
// ^[A-Za-z0-9._-]+$, holds 255 characters or fewer, and is neither "." nor "..".
func ValidName(s string) bool {
	if len(s) > maxNameLen || s == "." || s == ".." {
		return false
	}
	return nameRule.MatchString(s)
}

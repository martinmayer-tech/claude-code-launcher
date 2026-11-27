// Package projects checks that Claude Code trusts a folder and owns the
// project folders under the ccl data folder.
package projects

import "regexp"

// maxNameLen is the longest project name the store accepts.
const maxNameLen = 255

var nameRule = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// ValidName reports whether s is a legal project name. It matches
// ^[A-Za-z0-9._-]+$, holds 255 characters or fewer, and is neither "." nor "..".
func ValidName(s string) bool {
	if len(s) > maxNameLen || s == "." || s == ".." {
		return false
	}
	return nameRule.MatchString(s)
}

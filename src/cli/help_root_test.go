package cli

import (
	"strings"
	"testing"
)

func TestReq001ProjectRootHasItsOwnHelpPage(t *testing.T) {
	page, errOut, code := run("project", "root", "--help")
	if code != 0 || errOut != "" || !strings.Contains(page, "ccl project root [path]") || !strings.Contains(page, "~/d") {
		t.Fatalf("code %d, stderr %q, page:\n%s", code, errOut, page)
	}
	parent, _, _ := run("project", "--help")
	if !strings.Contains(parent, "ccl project root [path]") {
		t.Errorf("the project page lacks the root usage:\n%s", parent)
	}
}

func TestReq002ProjectAddPageStatesTheDefaultName(t *testing.T) {
	page, _, _ := run("project", "add", "--help")
	if !strings.Contains(page, "projects folder") || !strings.Contains(page, "hyphens") {
		t.Errorf("the add page lacks the default name rule:\n%s", page)
	}
}

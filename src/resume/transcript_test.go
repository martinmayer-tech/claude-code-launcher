package resume

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

const normalID = "11111111-2222-3333-4444-555555555555"

func normalTranscript() string {
	return strings.Join([]string{
		`{"type":"queue-operation","operation":"enqueue"}`,
		`{"type":"user","cwd":"/work/api","sessionId":"` + normalID + `","entrypoint":"cli","message":{"content":"hello"}}`,
		`{"type":"assistant","cwd":"/work/api","sessionId":"` + normalID + `"}`,
		`{"type":"last-prompt","lastPrompt":"fix the   login\nbug","sessionId":"` + normalID + `"}`,
		`{"type":"ai-title","aiTitle":"Fix login bug","sessionId":"` + normalID + `"}`,
		`{"type":"custom-title","customTitle":"My title","sessionId":"` + normalID + `"}`,
	}, "\n") + "\n"
}

func TestReq001NormalTranscript(t *testing.T) {
	p := writeFile(t, normalID+".jsonl", normalTranscript())
	tr, err := ReadTranscript(p)
	if err != nil {
		t.Fatal(err)
	}
	if tr.ID != normalID || tr.CWD != "/work/api" || tr.Title != "My title" || tr.Entrypoint != "cli" {
		t.Fatalf("got %+v", tr)
	}
	if !tr.Interactive() {
		t.Fatal("a cli session is interactive")
	}
}

func TestReq001TitleOrder(t *testing.T) {
	cases := map[string]struct{ records, want string }{
		"custom wins": {
			`{"type":"user","cwd":"/a"}` + "\n" + `{"type":"last-prompt","lastPrompt":"p"}` + "\n" + `{"type":"ai-title","aiTitle":"ai"}` + "\n" + `{"type":"custom-title","customTitle":"c"}` + "\n",
			"c",
		},
		"ai over prompt": {
			`{"type":"user","cwd":"/a"}` + "\n" + `{"type":"last-prompt","lastPrompt":"p"}` + "\n" + `{"type":"ai-title","aiTitle":"ai"}` + "\n",
			"ai",
		},
		"prompt last": {
			`{"type":"user","cwd":"/a"}` + "\n" + `{"type":"last-prompt","lastPrompt":"fix   the\n bug"}` + "\n",
			"fix the bug",
		},
		"latest custom title": {
			`{"type":"user","cwd":"/a"}` + "\n" + `{"type":"custom-title","customTitle":"old"}` + "\n" + `{"type":"custom-title","customTitle":"new"}` + "\n",
			"new",
		},
		"none": {`{"type":"user","cwd":"/a"}` + "\n", ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			tr, err := ReadTranscript(writeFile(t, "s.jsonl", c.records))
			if err != nil {
				t.Fatal(err)
			}
			if tr.Title != c.want {
				t.Fatalf("title %q, want %q", tr.Title, c.want)
			}
		})
	}
}

func TestReq001LongPromptTitleIsShort(t *testing.T) {
	long := strings.Repeat("word ", 60)
	p := writeFile(t, "s.jsonl", `{"type":"user","cwd":"/a"}`+"\n"+`{"type":"last-prompt","lastPrompt":"`+long+`"}`+"\n")
	tr, err := ReadTranscript(p)
	if err != nil {
		t.Fatal(err)
	}
	if n := len([]rune(tr.Title)); n > 80 || n < 70 {
		t.Fatalf("title has %d characters: %q", n, tr.Title)
	}
	if !strings.HasSuffix(tr.Title, "...") {
		t.Fatalf("title %q lacks the ellipsis", tr.Title)
	}
}

func TestReq001HostileTranscriptsNeverPanic(t *testing.T) {
	random := make([]byte, 4096)
	rand.New(rand.NewSource(1)).Read(random)
	cases := map[string]struct{ content, wantCWD string }{
		"empty":           {"", ""},
		"only newlines":   {"\n\n\n", ""},
		"truncated line":  {`{"type":"user","cwd":"/a","sessionId":"x"}` + "\n" + `{"type":"user","cwd":"/b","sessi`, "/a"},
		"unknown type":    {`{"type":"hologram","cwd":"/zzz","sessionId":"z"}` + "\n" + `{"type":"user","cwd":"/a"}` + "\n", "/a"},
		"random bytes":    {string(random), ""},
		"wrong types":     {`{"type":"user","cwd":42}` + "\n" + `{"type":7}` + "\n" + `[1,2,3]` + "\n" + `null` + "\n" + `"text"` + "\n", ""},
		"no type":         {`{"cwd":"/a"}` + "\n", ""},
		"bad json inside": {"{{{{\n}}}}\n" + `{"type":"user","cwd":"/a"}` + "\n", "/a"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			tr, err := ReadTranscript(writeFile(t, "s.jsonl", c.content))
			if err != nil {
				t.Fatalf("err %v", err)
			}
			if tr.CWD != c.wantCWD {
				t.Fatalf("cwd %q, want %q", tr.CWD, c.wantCWD)
			}
		})
	}
}

func TestReq001MissingFileIsAnError(t *testing.T) {
	if _, err := ReadTranscript(filepath.Join(t.TempDir(), "none.jsonl")); err == nil {
		t.Fatal("want an error")
	}
}

func TestReq001IDFallsBackToRecord(t *testing.T) {
	p := writeFile(t, "bad name.jsonl", `{"type":"user","cwd":"/a","sessionId":"abc-1"}`+"\n")
	tr, err := ReadTranscript(p)
	if err != nil {
		t.Fatal(err)
	}
	if tr.ID != "abc-1" {
		t.Fatalf("id %q", tr.ID)
	}
}

func TestReq001SkipsNonInteractive(t *testing.T) {
	p := writeFile(t, "s.jsonl", `{"type":"user","cwd":"/a","entrypoint":"sdk-cli"}`+"\n")
	tr, err := ReadTranscript(p)
	if err != nil {
		t.Fatal(err)
	}
	if tr.Interactive() {
		t.Fatal("an sdk-cli session is not interactive")
	}
}

type countingReader struct {
	data []byte
	read int
}

func (c *countingReader) ReadAt(p []byte, off int64) (int, error) {
	n := copy(p, c.data[off:])
	c.read += n
	return n, nil
}

func TestReq001LargeTranscriptReadsOnlyHeadAndTail(t *testing.T) {
	var b bytes.Buffer
	b.WriteString(`{"type":"user","cwd":"/work/big","sessionId":"big"}` + "\n")
	filler := `{"type":"assistant","cwd":"/work/other","message":"` + strings.Repeat("x", 900) + `"}` + "\n"
	for b.Len() < 5<<20 {
		b.WriteString(filler)
	}
	b.WriteString(`{"type":"custom-title","customTitle":"Tail title"}` + "\n")
	cr := &countingReader{data: b.Bytes()}
	tr, err := readTranscript(cr, int64(len(cr.data)), "big.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	if cr.read > 128<<10 {
		t.Fatalf("read %d bytes, want at most %d", cr.read, 128<<10)
	}
	if tr.CWD != "/work/big" || tr.Title != "Tail title" {
		t.Fatalf("got %+v", tr)
	}
}

func TestReq001PartialLinesAtWindowEdgesAreDropped(t *testing.T) {
	var b bytes.Buffer
	b.WriteString(`{"type":"user","cwd":"/work/edge"}` + "\n")
	for i := 0; b.Len() < 300<<10; i++ {
		fmt.Fprintf(&b, `{"type":"assistant","n":%d,"pad":"%s"}`+"\n", i, strings.Repeat("y", 500))
	}
	b.WriteString(`{"type":"custom-title","customTitle":"End"}` + "\n")
	cr := &countingReader{data: b.Bytes()}
	tr, err := readTranscript(cr, int64(len(cr.data)), "edge.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	if tr.CWD != "/work/edge" || tr.Title != "End" {
		t.Fatalf("got %+v", tr)
	}
}

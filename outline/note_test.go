package outline

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// folder is a new folder holding files, each name's text, under folders
// made as a name says.
func folder(t *testing.T, files map[string]string) string {
	t.Helper()
	d := t.TempDir()
	for name, text := range files {
		p := filepath.Join(d, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return d
}

// why is what an error says, "" for none.
func why(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// TestAddress: an address is path:line, cut at its last colon, else a path.
func TestAddress(t *testing.T) {
	if a := At("design/mouse", 3); a != "design/mouse:3" {
		t.Errorf("At: %s, want design/mouse:3", a)
	}
	for _, c := range []struct {
		id, path string
		line     int
	}{
		{"design/mouse:3", "design/mouse", 3},
		{"design/mouse", "design/mouse", 0},
		{"design/mouse:", "design/mouse:", 0},
		{"design/mouse:/one thing/", "design/mouse:/one thing/", 0},
		{"design/mouse:0", "design/mouse:0", 0},
		{"c:/sys/design/mouse:3", "c:/sys/design/mouse", 3},
		{":3", "", 3},
	} {
		path, line := Address(c.id)
		if path != c.path || line != c.line {
			t.Errorf("%q: %q %d, want %q %d", c.id, path, line,
				c.path, c.line)
		}
	}
}

// TestNoted: a note is a name with no dot, but a script's, or markdown's.
func TestNoted(t *testing.T) {
	for _, c := range []struct {
		name, text string
		note       bool
	}{
		{"design/view", "view: a program and its view\n", true},
		{"README", "", true},
		{"README.md", "# sys\n", true},
		{"sh/o", "#!/usr/bin/env rc\n", false},
		{"outline/note.go", "package outline\n", false},
		{"medium/shelf/run.mjs", "", false},
		{".gitignore", "bin\n", false},
	} {
		if got := Noted(c.name, []byte(c.text)); got != c.note {
			t.Errorf("%s: a note %v, want %v", c.name, got, c.note)
		}
	}
}

// TestFile: File reads text a person types, and refuses the rest, saying why.
func TestFile(t *testing.T) {
	d := folder(t, map[string]string{
		"view":       "view: a program and its view\n  messages\n",
		"window.png": "\x89PNG\r\n\x1a\n\x00",
		"big":        strings.Repeat("\n", Big+1),
	})
	if err := syscall.Mkfifo(filepath.Join(d, "fifo"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, text, why string }{
		{"view", "view: a program and its view\n  messages\n", ""},
		{".", "", "not a regular file"},
		{"fifo", "", "not a regular file"},
		{"window.png", "", "binary, a zero byte in it"},
		{"big", "", "over a megabyte"},
	} {
		p, want := filepath.Join(d, c.name), ""
		if c.why != "" {
			want = p + ": " + c.why
		}
		if b, err := File(p); string(b) != c.text || why(err) != want {
			t.Errorf("%s: %q %q, want %q %q", c.name, b, why(err),
				c.text, want)
		}
	}
}

// TestHead: the first item is the title, the items under it the lead.
func TestHead(t *testing.T) {
	for _, c := range []struct{ in, title, lead string }{
		{"", "", ""},
		{"view: a program and its view\n",
			"view: a program and its view", ""},
		{"view: a program and its view\n" +
			"  A program says what to show;\n" +
			"    a view draws it.\n" +
			"Messages, not calls\n",
			"view: a program and its view",
			"A program says what to show; a view draws it."},
	} {
		title, lead := Head(Text(strings.NewReader(c.in), "note"))
		if title != c.title || lead != c.lead {
			t.Errorf("%q: %q %q, want %q %q", c.in, title, lead,
				c.title, c.lead)
		}
	}
}

// TestNote: an address names a file at its line, a folder's README, or none.
func TestNote(t *testing.T) {
	d := folder(t, map[string]string{
		"design/README":     "design: sys's ideas, a note each\n",
		"design/view":       "view: a program and its view\n",
		"design/window.png": "\x89PNG\r\n\x1a\n\x00",
		"todo/04-page":      "a page view of fm and ed\n",
	})
	for _, c := range []struct {
		at, path string // in d
		line     int
		ok       bool
	}{
		{"design/view:3", "design/view", 3, true},
		{"design", "design/README", 0, true},
		{"todo", "", 0, false},
		{"design/gone", "", 0, false},
		{"design/window.png", "", 0, false},
	} {
		path, line, ok := Note(filepath.Join(d, c.at))
		want := filepath.Join(d, c.path)
		if ok != c.ok || ok && (path != want || line != c.line) {
			t.Errorf("%s: %q %d %v, want %q %d %v", c.at, path,
				line, ok, want, c.line, c.ok)
		}
	}
}

package outline

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// png is how a picture starts, with a zero byte, so no text.
const png = "\x89PNG\x00"

// An address is path:line or path:from,to, cut at its last colon, else a
// path.
func TestLines(t *testing.T) {
	for _, c := range []struct {
		id, path string
		from, to int
	}{
		{"design/mouse:3", "design/mouse", 3, 3},
		{"design/mouse", "design/mouse", 0, 0},
		{"design/mouse:", "design/mouse:", 0, 0},
		{"design/mouse:/one thing/", "design/mouse:/one thing/", 0, 0},
		{"design/mouse:0", "design/mouse:0", 0, 0},
		{"c:/sys/design/mouse:3", "c:/sys/design/mouse", 3, 3},
		{":3", "", 3, 3},
		{"design/mouse:3,4", "design/mouse", 3, 4},
		{"design/mouse:4,3", "design/mouse:4,3", 0, 0},
		{"design/mouse:3,", "design/mouse:3,", 0, 0},
	} {
		path, from, to := Lines(c.id)
		if path != c.path || from != c.from || to != c.to {
			t.Errorf("%q: %q %d %d, want %q %d %d", c.id, path,
				from, to, c.path, c.from, c.to)
		}
	}
}

// A note has a name with no dot and is no script, or is markdown.
func TestNoted(t *testing.T) {
	for _, c := range []struct {
		name, text string
		note       bool
	}{
		{"design/view", "view: a program and its view", true},
		{"README", "", true},
		{"README.md", "# sys", true},
		{"sh/o", "#!/usr/bin/env rc", false},
		{"outline/note.go", "package outline", false},
		{"cmd/ol/4-render/07-python/03-script.py", "", false},
		{".gitignore", "bin", false},
	} {
		if got := Noted(c.name, []byte(c.text)); got != c.note {
			t.Errorf("%s: a note %v, want %v", c.name, got, c.note)
		}
	}
}

// File reads text a person types, and refuses the rest, saying why.
func TestFile(t *testing.T) {
	d := folder(t, map[string]string{
		"view":       "a program and its view",
		"window.png": png,
		"big":        strings.Repeat(" ", Big+1),
	})
	if err := syscall.Mkfifo(filepath.Join(d, "fifo"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, text, why string }{
		{"view", "a program and its view", ""},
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

// An address names a file at its line, a folder's README, or none.
func TestNote(t *testing.T) {
	d := folder(t, map[string]string{
		"design/README":     "sys's ideas, a note each",
		"design/view":       "a program and its view",
		"design/window.png": png,
		"todo/04-page":      "a page view of fm and ed",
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

// Where you were is the key that goes back and the place's name, a commit's
// hash short, but not a file's named as one, a url whole, and nothing once the
// place is gone, or at first.
func TestWas(t *testing.T) {
	const hash = "c5cc061506fb11dbe0a775c3d722bd21c3fd812c"
	sys := filepath.Join(t.TempDir(), "sys")
	for _, name := range []string{"design/mouse", hash} {
		at := filepath.Join(sys, name)
		os.MkdirAll(filepath.Dir(at), 0o755)
		os.WriteFile(at, nil, 0o644)
	}
	for _, c := range []struct{ at, says string }{
		{sys + "/design/mouse:3", "- mouse:3"},
		{sys + "/design/mouse:3,5", "- mouse:3,5"},
		{sys + "/design", "- design"},
		{sys + ":" + hash, "- sys:c5cc061"},
		{sys + "/" + hash, "- " + hash},
		{"https://example.org/view", "- https://example.org/view"},
		{sys + "/design/view:3", ""},
		{sys + "/view", ""},
		{"", ""},
	} {
		if got := strings.Join(Was(c.at), "|"); got != c.says {
			t.Errorf("%q: %q, want %q", c.at, got, c.says)
		}
	}
}

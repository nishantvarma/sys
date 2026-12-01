// Package test runs tangle, built from this tree as ./build builds it,
// on trees of the test's own.
package test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A ref is its chunk, or stops the tangle where it names none, or is text.
func TestRefs(t *testing.T) {
	tangle := filepath.Join(t.TempDir(), "tangle")
	build := exec.Command("go", "build", "-o", tangle, "main.go")
	build.Dir = ".."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	const head, paste = "package main\n\n", "func paste() {}\n"
	const tangled = "tangled 1 chunks -> main.go\n"
	esc := `// \<<paste>> finds buffer/paste`
	format := `var e = "%s: <<%s>> names no chunk"`
	for _, c := range []struct {
		root       string
		code       int
		said, made string
	}{
		{head + "<<paste>>\n", 0, tangled, head + paste},
		{head + "<<cut>>\n", 1, "@main.go: <<cut>> names no chunk\n",
			""},
		{head + "<<paste>>\n\n" + esc + "\n", 0, tangled,
			head + paste + "\n// <<paste>> finds buffer/paste\n"},
		{head + "<<paste>>\n\n" + format + "\n", 0, tangled,
			head + paste + "\n" + format + "\n"},
	} {
		dir := t.TempDir()
		for name, body := range map[string]string{
			"@main.go":             c.root,
			"1-buffer/25-paste.go": paste,
		} {
			p := filepath.Join(dir, name)
			err := os.MkdirAll(filepath.Dir(p), 0o755)
			if err == nil {
				err = os.WriteFile(p, []byte(body), 0o644)
			}
			if err != nil {
				t.Fatal(err)
			}
		}
		cmd := exec.Command(tangle)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if cmd.ProcessState == nil {
			t.Fatal(err)
		}
		code := cmd.ProcessState.ExitCode()
		made, _ := os.ReadFile(filepath.Join(dir, "main.go"))
		if string(out) != c.said || code != c.code ||
			string(made) != c.made {
			t.Errorf("%q: %q, exit %d, %q; want %q, %d, %q",
				c.root, out, code, made, c.said, c.code,
				c.made)
		}
	}
}

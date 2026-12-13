package test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// kinds is the memory in git, with note, note:4, build, view, a link to it,
// a name ending in a bracket and one with a blank, and HEAD to name.
func kinds(t *testing.T) memory {
	m := newMemory(t)
	plant(t, m.work, map[string]string{"view/README": "view: a program" +
		" and its view\n", "notes(1)": "x\n", "my note": "x\n"})
	link := filepath.Join(m.work, "dirlink")
	if err := os.Symlink("view", link); err != nil {
		t.Fatal(err)
	}
	m.run(t, "git", "init", "-q")
	m.run(t, "git", "add", ".")
	m.run(t, "git", "-c", "user.name=t", "-c", "user.email=t@t", "commit",
		"-qm", "the folder")
	return m
}

// said is what a program printed, without its last newline.
func (m memory) said(t *testing.T, args ...string) string {
	return strings.TrimSuffix(m.run(t, args...), "\n")
}

// ended is how a program ended, which may be a failure: what it printed,
// what it said on stderr and its exit status, a line each.
func (m memory) ended(t *testing.T, args ...string) string {
	t.Helper()
	c := m.command(args...)
	var errs strings.Builder
	c.Stderr = &errs
	out, err := c.Output()
	if _, failed := err.(*exec.ExitError); err != nil && !failed {
		t.Fatal(err)
	}
	return lines("out: "+strings.TrimSuffix(string(out), "\n"),
		"err: "+strings.TrimSuffix(errs.String(), "\n"),
		fmt.Sprint("status: ", c.ProcessState.ExitCode()))
}

// p is what p printed, handed args.
func (m memory) p(t *testing.T, args string) string {
	return m.said(t, append([]string{"p"}, strings.Fields(args)...)...)
}

// TestKind: c -k says what a word names, its punctuation stripped, or none.
func TestKind(t *testing.T) {
	m := kinds(t)
	for _, c := range []struct{ word, want string }{
		{"note", "file"},
		{"note:4", "line"},
		{"view", "dir"},
		{"dirlink", "dir"},
		{"build", "program"},
		{"notes(1)", "file"},
		{"note:4,", "line"},
		{"https://example.org", "url"},
		{"HEAD", "commit"},
		{"nothing", ""},
	} {
		same(t, "c -k "+c.word, m.said(t, "c", "-k", c.word), c.want)
	}
}

// TestHeld: c makes cur whatever has a kind, a commit with its repository, and
// a word with none leaves cur; m 0 is cur whole.
func TestHeld(t *testing.T) {
	m := kinds(t)
	head := m.work + ":" + m.said(t, "git", "rev-parse", "HEAD")
	for _, c := range []struct{ word, want string }{
		{"HEAD", head},
		{"nothing", head},
		{"https://example.org:80", "https://example.org:80"},
		{head, head},
	} {
		m.run(t, "c", c.word)
		same(t, "c "+c.word, m.said(t, "m", "0"), c.want)
	}
}

// TestBare: c alone is the thing, with no line and no repository.
func TestBare(t *testing.T) {
	m := kinds(t)
	for _, c := range []struct{ word, want string }{
		{"note:4", "note"},
		{"https://example.org:80", "https://example.org:80"},
		{"HEAD", m.said(t, "git", "rev-parse", "HEAD")},
	} {
		m.run(t, "c", c.word)
		same(t, "c, at "+c.word, m.said(t, "c"), c.want)
	}
}

// verbbed is kinds, and o and v, with a spawn that says what it is asked.
func verbbed(t *testing.T) memory {
	m := kinds(t)
	scripts(t, m.bin, "o", "v")
	saying(t, m.bin, "spawn")
	return m
}

// TestShow: o opens a url and a commit, and v shows a commit's patch.
func TestShow(t *testing.T) {
	m := verbbed(t)
	for _, c := range []struct{ run, want string }{
		{"o https://example.org",
			"spawn microsoft-edge https://example.org"},
		{"o HEAD", githeld + "show HEAD"},
		{"v HEAD", githeld + "show HEAD"},
	} {
		same(t, c.run, m.said(t, strings.Fields(c.run)...), c.want)
	}
}

// TestShowWhere: a commit at cur is shown in its repository, from any folder.
func TestShowWhere(t *testing.T) {
	m := verbbed(t)
	copied(t, m.bin, "spawn=build") // marks the folder it is run in
	m.run(t, "c", "HEAD")
	m.run(t, "sh", "-c", "cd .. && o")
	same(t, "o, from outside", m.said(t, "ls", "built"), "built")
}

// TestKindRead: c -k with no word reads lines and says each one's kind.
func TestKindRead(t *testing.T) {
	m := kinds(t)
	for _, c := range []struct{ in, want string }{
		{lines("note:4:  plain data", "", "view"),
			lines("line", "", "dir")},
	} {
		read := `printf '%s\n' "$1" | c -k`
		got := m.said(t, "sh", "-c", read, "sh", c.in)
		same(t, "read "+c.in, got, c.want)
	}
}

// TestVerbs: c -v says a word's verbs, a * on those that ask first.
func TestVerbs(t *testing.T) {
	m := kinds(t)
	// names is awk's reading of a row: its name and key, and a *
	names := `awk '{ s = $4 " " $2; if ($3 == "*") s = s " *"; print s }'`
	file := lines("open o", "edit e", "render r", "diff v", "log l",
		"paste p", "copy c", "rename m *", "delete d *")
	for _, c := range []struct{ word, want string }{
		{"note:4", file},
		{"note", file},
		{"build", lines("edit e", "open o *", "render r", "diff v",
			"log l", "paste p", "copy c", "rename m *",
			"delete d *")},
		{"view", lines("open o", "diff v", "render r", "log l",
			"paste p", "copy c", "rename m *", "delete d *")},
		{"https://example.org", lines("open o", "paste p", "copy c")},
		{"nothing", lines()},
		{"HEAD", lines("show s", "paste p", "copy c", "checkout k *",
			"cherry-pick h *")},
	} {
		listed := "c -v " + c.word + " | " + names
		same(t, "c -v "+c.word, m.said(t, "sh", "-c", listed), c.want)
	}
}

// TestLooks: c -v says the lens a look turns to, and a - for a do.
func TestLooks(t *testing.T) {
	m := kinds(t)
	// named is awk's reading of a row: its name and its lens
	named := `awk '{ print $4, $5 }'`
	for _, c := range []struct{ word, want string }{
		{"view", lines("open -", "diff diff", "render render",
			"log log", "paste -", "copy -", "rename -",
			"delete -")},
		{"HEAD", lines("show -", "paste -", "copy -", "checkout -",
			"cherry-pick -")},
	} {
		listed := "c -v " + c.word + " | " + named
		same(t, "c -v "+c.word, m.said(t, "sh", "-c", listed), c.want)
	}
}

// saying plants programs that say their name and what they are asked.
func saying(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, name := range names {
		copied(t, dir, name+"=say")
	}
}

// lookbed is kinds, and the programs p hands a word to.
func lookbed(t *testing.T) memory {
	m := kinds(t)
	scripts(t, m.bin, "p")
	saying(t, m.bin, "e", "o", "spawn")
	return m
}

// githeld is what spawn is asked for a git row: git run and kept till Return.
const githeld = `spawn -t sh -c "$@"; pause sh git `

// TestLook: p looks at a word with the first verb of its kind.
func TestLook(t *testing.T) {
	m := lookbed(t)
	for _, c := range []struct{ args, want string }{
		{"note", "o note"},
		{"note:4", "o note:4"},
		{"view", "o view"},
		{"build", "e build"},
		{"notes(1)", "o notes(1)"},
		{"https://example.org",
			"spawn microsoft-edge https://example.org"},
		{"HEAD", githeld + "show HEAD"},
	} {
		same(t, "p "+c.args, m.p(t, c.args), c.want)
	}
}

// TestLookNone: p says a word that names nothing, and runs nothing: at a
// shell on stderr, failing, and in tmux on its message line, last, ending
// well.
func TestLookNone(t *testing.T) {
	m := lookbed(t)
	asked := stubs(t, m.bin, "tmux=record")
	for _, c := range []struct{ args, want string }{
		{"nothing", lines("out: ", "err: no object", "status: 1",
			"tmux: ")},
		{"%1 nothing", lines("out: ", "err: ", "status: 0",
			"tmux: tmux display -t %1 no object")},
	} {
		os.Remove(asked)
		got := m.ended(t, append([]string{"p"},
			strings.Fields(c.args)...)...)
		b, _ := os.ReadFile(asked)
		told := strings.Split(strings.TrimSpace(string(b)), "\n")
		got += "\ntmux: " + told[len(told)-1]
		same(t, "p "+c.args, got, c.want)
	}
}

// TestLookBlank: no word, a click on blank space, p ends well and says
// nothing, though c takes the empty word in git for the folder of its root.
func TestLookBlank(t *testing.T) {
	m := lookbed(t)
	stubs(t, m.bin, "tmux=record")
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{""}, lines("out: ", "err: ", "status: 0")},
		{[]string{"%1"}, lines("out: ", "err: ", "status: 0")},
	} {
		got := m.ended(t, append([]string{"p"}, c.args...)...)
		same(t, fmt.Sprintf("p %q", c.args), got, c.want)
	}
}

// TestLookVerb: p -v picks the verb of its key; a look lands as a lens.
func TestLookVerb(t *testing.T) {
	m := lookbed(t)
	for _, c := range []struct{ args, want string }{
		{"-v r note:4", "spawn -t ol render note"},
		{"-v o build", "o build"},
	} {
		same(t, "p "+c.args, m.p(t, c.args), c.want)
	}
}

// TestDelete: delete takes a link and not what it points to, and leaves cur
// at the folder it was in.
func TestDelete(t *testing.T) {
	m := kinds(t)
	plant(t, m.work, map[string]string{"keep/file": "x\n"})
	link := filepath.Join(m.work, "link")
	if err := os.Symlink("keep", link); err != nil {
		t.Fatal(err)
	}
	m.run(t, "c", "-x", "link", "d")
	for _, c := range []struct {
		path string
		left bool
	}{
		{"link", false},
		{"keep/file", true},
	} {
		_, err := os.Lstat(filepath.Join(m.work, c.path))
		left := fmt.Sprint(err == nil)
		same(t, c.path+" is left", left, fmt.Sprint(c.left))
	}
	same(t, "cur", m.said(t, "c"), m.work)
}

// TestDo: a verb that does runs its line on the word: copy gives the
// clipboard the word, paste the shell's prompt, and rename the path, a blank
// in it kept from being two words.
func TestDo(t *testing.T) {
	m := kinds(t)
	asked := stubs(t, m.bin, "xclip=xclip-held", "p=record",
		"studio=record", "spawn=record")
	for _, c := range []struct{ word, key, want string }{
		{"note", "c", "xclip -selection clipboard note"},
		{"note", "p", "p -a note"},
		{"HEAD", "s", githeld + "show HEAD"},
		{"HEAD", "k", githeld + "checkout HEAD"},
		{"HEAD", "h", githeld + "cherry-pick HEAD"},
		{"my note", "m", `studio hand mv ` + m.work + `/my\ note`},
	} {
		os.Remove(asked)
		m.run(t, "c", "-x", c.word, c.key)
		got, _ := os.ReadFile(asked)
		did := strings.TrimSuffix(string(got), "\n")
		same(t, c.word+" "+c.key, did, c.want)
	}
}

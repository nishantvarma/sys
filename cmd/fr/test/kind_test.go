package test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "sys/lib/char"
)

// githeld is what spawn is asked for a git row: git run and kept till Return.
const githeld = `spawn -t pause git `

// verbbed is kinds, and the words o, e, r, d, h and i, with a spawn that says
// what it is asked, and an ol too.
func verbbed(t *testing.T) memory {
	m := kinds(t)
	scripts(t, m.bin, "o", "e", "lens", "r", "d", "h", "i", "unsaved")
	copied(t, m.bin, "ol=say", "spawn=say")
	return m
}

// lookbed is kinds, and the programs click hands a word to.
func lookbed(t *testing.T) memory {
	m := kinds(t)
	scripts(t, m.bin, "click", "lens")
	copied(t, m.bin, "e=say", "o=say", "spawn=say")
	return m
}

// TestKind: c -k says what a word names, its punctuation stripped, or none.
func TestKind(t *testing.T) {
	m := kinds(t)
	for _, c := range []struct{ word, want string }{
		{"note", "file"},
		{"note:4", "line"},
		{"view", "folder"},
		{"dirlink", "folder"},
		{"build", "program"},
		{"build:1", "line"},
		{"notes(1)", "file"},
		{"note:4,", "line"},
		{"https://example.org", "url"},
		{"HEAD", "commit"},
		{"nothing", ""},
	} {
		same(t, "c -k "+c.word, m.said(t, "c", "-k", c.word), c.want)
	}
}

// TestNoun: c -n says all that a verb asks of its noun, a line each: the kind,
// the address whole, the thing alone, its place, and where its text is. A link
// is the thing, and its address what it leads to.
func TestNoun(t *testing.T) {
	m := kinds(t)
	head := m.work + ":" + m.said(t, "git", "rev-parse", "HEAD")
	const url = "https://example.org"
	for _, c := range []struct{ word, want string }{
		{"note", lines("file", "note", "note", "-", "note")},
		{"note:4", lines("line", "note:4", "note", "4", "note")},
		{"note:/draw/", lines("line", "note:5", "note", "5", "note")},
		{"note:/Mess/,/draw/", lines("line", "note:3,5", "note", "3,5",
			"note")},
		{"note:/view/,/view/", lines("line", "note:1,5", "note", "1,5",
			"note")},
		{"build", lines("program", "build", "build", "-", "build")},
		{"dirlink", lines("folder", "view", "dirlink", "-", "-")},
		{"HEAD", lines("commit", head, "HEAD", m.work, "-")},
		{url, lines("url", url, url, "-", "-")},
	} {
		same(t, "c -n r "+c.word, m.said(t, "c", "-n", "r", c.word),
			c.want)
	}
}

// TestThisKind: with no word c -k and c -v are of cur whole, its line too.
func TestThisKind(t *testing.T) {
	m := kinds(t)
	m.run(t, "c", "note:4")
	same(t, "c -k", m.said(t, "c", "-k"), "line")
	same(t, "c -v", m.said(t, "c", "-v"), m.said(t, "c", "-v", "note:4"))
}

// TestHeld: c makes cur whatever has a kind, a commit with its repository, and
// a word with none leaves cur, and - goes back; c -a is cur whole.
func TestHeld(t *testing.T) {
	m := kinds(t)
	head := m.work + ":" + m.said(t, "git", "rev-parse", "HEAD")
	for _, c := range []struct{ word, want string }{
		{"HEAD", head},
		{"nothing", head},
		{"https://example.org:80", "https://example.org:80"},
		{head, head},
		{"note:4", "note:4"},
		{".:HEAD", head},
		{"-", "note:4"},
		{"-", head},
	} {
		m.run(t, "c", c.word)
		same(t, "c "+c.word, m.said(t, "c", "-a"), c.want)
	}
}

// TestScreen: c reads a word off the screen as a tool printed it in view: from
// there, or else from the repository's top, with its line and no mark or text
// round it.
func TestScreen(t *testing.T) {
	m := kinds(t)
	plant(t, m.work, map[string]string{"view/build": text("#!/bin/sh")})
	head := m.said(t, "git", "rev-parse", "HEAD")
	for _, c := range []struct{ word, want string }{
		{"build", "view/build"},
		{"build:1:7:", "view/build:1"},
		{"(../build:1)", "build:1"},
		{"note:4:plain", "note:4"},
		{"note:4,5", "note:4,5"},
		{"b/note", "note"},
		{m.work + "/note:4", "note:4"},
		{head[:7], m.work + ":" + head},
		{"<https://example.org>", "https://example.org"},
		{"https://example.org/view).", "https://example.org/view"},
		{"(https://example.org/notes(1))",
			"https://example.org/notes(1)"},
	} {
		m.run(t, "sh", "-c", `cd view && c "$1"`, "sh", c.word)
		same(t, "c "+c.word, m.said(t, "c", "-a"), c.want)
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

// TestVerbs: c -v says a word's verbs, a row each: its kind, its key, * where
// it asks first, its name, and the lens a look turns to. A program has a
// file's, and runs.
func TestVerbs(t *testing.T) {
	m := kinds(t)
	for _, c := range []struct{ word, want string }{
		{"note:4", lines(
			"line o - open -",
			"line e - edit -",
			"line r - read read",
			"line d - diff diff",
			"line h - hist hist",
			"line m - mark -",
			"line p - put -",
			"line y - copy -",
			"line x - move -",
			"line X * remove -")},
		{"build", lines(
			"program o - open -",
			"program e - edit -",
			"program ! - run -",
			"program r - read read",
			"program d - diff diff",
			"program h - hist hist",
			"program m - mark -",
			"program p - put -",
			"program y - copy -",
			"program x - move -",
			"program X * remove -")},
		{"view", lines(
			"folder o - open -",
			"folder r - read read",
			"folder d - diff diff",
			"folder h - hist hist",
			"folder m - mark -",
			"folder p - put -",
			"folder y - copy -",
			"folder x - move -",
			"folder X * remove -")},
		{"https://example.org", lines(
			"url o - open -",
			"url m - mark -",
			"url p - put -",
			"url y - copy -")},
		{"HEAD", lines(
			"commit o - open -",
			"commit d - diff diff",
			"commit h - hist hist",
			"commit m - mark -",
			"commit p - put -",
			"commit y - copy -",
			"commit k * checkout -",
			"commit g * cherry-pick -")},
		{"nothing", ""},
	} {
		same(t, "c -v "+c.word, m.said(t, "c", "-v", c.word), c.want)
	}
}

// TestDo: c -x runs the verb of its key on the word: copy gives the clipboard
// the word, put the shell's prompt, and move the path, a blank in it kept
// from being two words.
func TestDo(t *testing.T) {
	m := kinds(t)
	asked := stubs(t, m.bin, "xclip=xclip-held", "click=record",
		"fr=record", "spawn=record")
	for _, c := range []struct{ word, key, want string }{
		{"note", "y", "xclip -selection clipboard note"},
		{"note", "p", "click -a note"},
		{"HEAD", "k", githeld + "checkout HEAD"},
		{"HEAD", "g", githeld + "cherry-pick HEAD"},
		{"build", "!", "spawn -t pause " + m.work + "/build"},
		{"my note", "x", `fr hand x ` + m.work + `/my\ note`},
	} {
		os.Remove(asked)
		m.run(t, "c", "-x", c.word, c.key)
		got, _ := os.ReadFile(asked)
		did := strings.TrimSuffix(string(got), NL)
		same(t, c.word+" "+c.key, did, c.want)
	}
}

// TestRemove: remove takes a link and not what it points to, a slash after it
// or none, and leaves cur at the folder it was in.
func TestRemove(t *testing.T) {
	m := kinds(t)
	scripts(t, m.bin, "X", "each", "nouns", "take", "together", "unsaved",
		"written")
	link := filepath.Join(m.work, "dirlink")
	for _, run := range []string{"c -x dirlink X", "X dirlink/"} {
		m.run(t, strings.Fields(run)...)
		if _, err := os.Lstat(link); err == nil {
			t.Fatal(run + ": dirlink is left")
		}
		if _, err := os.Stat(m.work + "/view/README"); err != nil {
			t.Fatal(run + ": view/README is gone")
		}
		same(t, run+": cur", m.said(t, "c"), m.work)
		if err := os.Symlink("view", link); err != nil {
			t.Fatal(err)
		}
	}
}

// TestLook: click looks at a word with the first verb of its kind, its line
// kept, and a bracket that ends its name, and text after a name let go. A url
// goes to the browser with no mark round it.
func TestLook(t *testing.T) {
	m := lookbed(t)
	for _, c := range []struct{ args, want string }{
		{"note:4", "o note:4"},
		{"notes(1)", "o notes(1)"},
		{"note:draw", "o note:draw"},
		{"HEAD", githeld + "show HEAD"},
		{"<https://example.org>",
			"spawn microsoft-edge https://example.org"},
	} {
		run := "click " + c.args
		same(t, run, m.said(t, strings.Fields(run)...), c.want)
	}
}

// TestLookNone: click says a word that names nothing, and runs nothing: at a
// shell on stderr, failing, and in tmux on its message line, last, ending
// well.
func TestLookNone(t *testing.T) {
	m := lookbed(t).inTmux()
	asked := stubs(t, m.bin, "tmux=record")
	for _, c := range []struct{ args, want string }{
		{"nothing", lines(failed("no object"), "tmux: ")},
		{"these", lines(failed("no object"), "tmux: ")},
		{"-t %1 nothing", lines("out: ", "err: ", "status: 0",
			"tmux: tmux display -t %1 no object")},
	} {
		os.Remove(asked)
		got := m.ended(t, append([]string{"click"},
			strings.Fields(c.args)...)...)
		b, _ := os.ReadFile(asked)
		told := strings.Split(strings.TrimSpace(string(b)), NL)
		got += NL + "tmux: " + told[len(told)-1]
		same(t, "click "+c.args, got, c.want)
	}
}

// TestLookBlank: no word, a click on blank space, click ends well and says
// nothing, though c takes the empty word in git for the folder of its root.
// Nor does c -x, which is what c hears of a click on the word -x.
func TestLookBlank(t *testing.T) {
	m := lookbed(t).inTmux()
	stubs(t, m.bin, "tmux=record")
	for _, args := range [][]string{{"click", ""},
		{"click", "-t", "%1"}, {"c", "-x"}} {
		same(t, fmt.Sprintf("%q", args), m.ended(t, args...),
			lines("out: ", "err: ", "status: 0"))
	}
}

// TestTook: a left click tells tmux's message line what cur became and its
// kind, and of a word that names nothing it tells nothing, nor of a lone dash,
// a list's mark in prose.
func TestTook(t *testing.T) {
	m := lookbed(t).inTmux()
	asked := stubs(t, m.bin, "tmux=record")
	for _, c := range []struct{ word, want string }{
		{"note:4", "tmux display -C -t %1 #{@cur}  line"},
		{"view", "tmux display -C -t %1 #{@cur}  folder"},
		{"-", ""},
		{"nothing", ""},
	} {
		os.Remove(asked)
		m.run(t, "sh", "-c", "echo '"+c.word+"' | click -t %1 -c -")
		told := m.said(t, "sed", "-n", "/display -C/p", asked)
		same(t, "click -c "+c.word, told, c.want)
	}
}

// TestNoTmux: where $TMUX and $TMUX_PANE are empty, no script asks tmux for
// anything, for it would answer about the window in sight. spawn opens st.
func TestNoTmux(t *testing.T) {
	m := lookbed(t)
	scripts(t, m.bin, "spawn")
	asked := stubs(t, m.bin, "tmux=record", "st=record")
	told := func() string {
		b, _ := os.ReadFile(asked)
		return strings.TrimSuffix(string(b), NL)
	}
	for _, c := range []struct{ run, want string }{
		{"c note:4", ""},
		{"click note:4", ""},
		{"click -c note:4", ""},
		{"spawn -t ls", "st ls"},
	} {
		os.Remove(asked)
		m.run(t, append([]string{"env", "TMUX=", "TMUX_PANE=",
			"DISPLAY="}, strings.Fields(c.run)...)...)
		settle(func() bool { return told() == c.want })
		same(t, c.run, told(), c.want)
	}
}

// TestShow: o opens a url and a commit, a markdown note in read, and a
// program in ed, or a line of it, and runs none; one that is no text it
// refuses.
func TestShow(t *testing.T) {
	m := verbbed(t)
	plant(t, m.work, map[string]string{"note.md": text("# note")})
	m.run(t, "sh", "-c", "cp $(command -v cat) built")
	for _, c := range []struct{ run, want string }{
		{"o build", "spawn -t ed build"},
		{"o https://example.org",
			"spawn microsoft-edge https://example.org"},
		{"o HEAD", githeld + "show HEAD"},
		{"o build:1", "spawn -t ed +1 build"},
		{"o note.md", "spawn -t ol read note.md"},
	} {
		same(t, c.run, m.said(t, strings.Fields(c.run)...), c.want)
	}
	same(t, "o built", m.ended(t, "o", "built"),
		failed("o: nothing here opens it: "+m.work+"/built"))
}

// TestShowThere: on a desk o goes to the name that shows the thing, and ends
// well.
func TestShowThere(t *testing.T) {
	m := verbbed(t)
	asked := stubs(t, m.bin, "fr=record")
	plant(t, m.work, map[string]string{"note.md": text("# note")})
	for _, c := range []struct{ run, want string }{
		{"o view", "fr go fm"},
		{"o note.md", "fr go read"},
		{"o note", "fr go edit"},
		{"o build", "fr go edit"},
		{"o note:4", "fr go edit"},
	} {
		os.Remove(asked)
		m.run(t, strings.Fields(c.run)...)
		same(t, c.run, m.said(t, "cat", asked), c.want)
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

// TestLens: r, d, h and i open a lens of the thing given, which is this from
// then on, or with none a lens that follows this; and so does c -x by the key.
// cur is note before each.
func TestLens(t *testing.T) {
	m := verbbed(t)
	head := m.said(t, "git", "rev-parse", "HEAD")
	for _, c := range []struct{ run, want, cur string }{
		{"r", "spawn -t ol read", "note"},
		{"r view", "spawn -t ol read view", "view"},
		{"d note:4", "spawn -t ol diff note:4", "note:4"},
		{"h note", "spawn -t ol hist note", "note"},
		{"i", "spawn -t ol info", "note"},
		{"c -x note:4 r", "spawn -t ol read note:4", "note:4"},
		{"d HEAD", "spawn -t ol diff " + m.work + ":" + head,
			m.work + ":" + head},
	} {
		m.run(t, "c", "note")
		same(t, c.run, m.said(t, "sh", "-c", typed(c.run)), c.want)
		same(t, c.run+", cur", m.said(t, "c", "-a"), c.cur)
	}
}

// TestPrinted: into a pipe r, d, h and i print what they would show, and leave
// this alone.
func TestPrinted(t *testing.T) {
	m := verbbed(t)
	for _, c := range []struct{ run, want string }{
		{"r view", "ol -p read view"},
		{"d note:4", "ol -p diff note:4"},
		{"h", "ol -p hist"},
		{"i view", "ol -p info view"},
		{"r note:4", "  plain data, a line each"},
	} {
		m.run(t, "c", "note")
		same(t, c.run, m.said(t, strings.Fields(c.run)...), c.want)
		same(t, c.run+", cur", m.said(t, "c", "-a"), "note")
	}
}

// TestPart: d of a thing prints what changed in that alone, by its rows.
func TestPart(t *testing.T) {
	m := verbbed(t)
	os.Remove(filepath.Join(m.bin, "ol"))
	ol, _ := filepath.Abs("../../../bin/ol")
	os.Symlink(ol, filepath.Join(m.bin, "ol"))
	plant(t, m.work, map[string]string{"build": text("#!/bin/rc"),
		"view/README": text("a view")})
	for _, c := range []struct{ run, want string }{
		{"d", "unstaged build view/README"},
		{"d build", "build"},
		{"d build:1", "build"},
		{"d view", "view/README"},
		{"cd view; d README", "README"},
		{"d note", ""},
	} {
		got := m.run(t, "bash", "-c", c.run+
			` | sed -n 's/^\([^#: ]*\): .*[+].*/\1/p' | xargs`)
		same(t, c.run, strings.TrimSpace(got), c.want)
	}
}

// TestNoLens: a word that cannot show a thing says why, and fails.
func TestNoLens(t *testing.T) {
	m := verbbed(t)
	for _, c := range []struct{ run, why string }{
		{"d nothing", "d: it names nothing: nothing"},
		{"r HEAD", "r: read shows no commit: d shows its change"},
		{"h https://example.org", "h: hist shows no url"},
		{"e https://example.org",
			"e: ed edits no url: https://example.org"},
		{"e view", "e: ed edits no folder: view"},
		{"e -", "e: nowhere to go back to"},
		{"o nothing", "o: it names nothing: nothing"},
	} {
		same(t, c.run, m.ended(t, strings.Fields(c.run)...),
			failed(c.why))
	}
}

// TestSearch: s starts each hit with its address, though it is not on a
// screen, and takes any noun with a text, as f does a folder.
func TestSearch(t *testing.T) {
	needs(t, "fd", "rg")
	m := kinds(t)
	plant(t, m.work, map[string]string{
		"plan": text("buy pear", "TODO call bob")})
	scripts(t, m.bin, "f", "s", "seek")
	m.run(t, "bash", "-c",
		"c plan >$(c -a these); c -a plan >$(c -a marks)")
	for _, c := range []struct{ run, want string }{
		{"s TODO plan", "plan:2:TODO call bob"},
		{"s TODO this", "plan:2:TODO call bob"},
		{"s -g plan TODO this", "plan:2:TODO call bob"},
		{"s plan marks", "marks:1:plan"},
	} {
		same(t, c.run, m.said(t, strings.Fields(c.run)...), c.want)
	}
	m.run(t, "c", "view")
	same(t, "f this", m.said(t, "f", ".", "this"), "view/README")
	same(t, "s TODO %1", m.ended(t, "s", "TODO", "%1"),
		failed("s: it runs, and is no file: %1"))
}

// TestYourTools: a script works by Plan 9's tools, and what it starts for you
// by yours, those of u: a verb typed for a thing, and a program that spawn
// starts in a window of its own or in tmux.
func TestYourTools(t *testing.T) {
	m := newMemory(t)
	scripts(t, m.bin, "on", "pause", "spawn")
	plant(t, m.bin, map[string]string{
		"bracket": text("#!/bin/sh"),
		"fr":      text("#!/bin/sh", "exit 1"),
		"st":      text("#!/bin/sh", `exec "$@"`),
		"stty":    text("#!/bin/sh"),
		"tmux":    text("#!/bin/sh", `shift 3; exec "$@"`)})
	plant(t, m.work, map[string]string{
		"build": text("#!/bin/sh", "command -v grep >grep")})
	grep := func() string {
		b, _ := os.ReadFile(filepath.Join(m.work, "grep"))
		return strings.TrimSuffix(string(b), NL)
	}
	yours := m.said(t, "u", "sh", "-c", "command -v grep")
	for _, run := range []string{"on note ./build",
		"spawn ./build", "TMUX=on spawn -t ./build"} {
		os.Remove(filepath.Join(m.work, "grep"))
		m.run(t, append([]string{"env", "DISPLAY="},
			strings.Fields(run)...)...)
		settle(func() bool { return grep() == yours })
		same(t, run, grep(), yours)
	}
}

// TestSpawnNone: spawn says which program is not there, and starts none.
func TestSpawnNone(t *testing.T) {
	m := kinds(t)
	scripts(t, m.bin, "spawn")
	for _, args := range []string{"nosuch note", "-t nosuch note"} {
		same(t, "spawn "+args,
			m.ended(t, strings.Fields("spawn "+args)...),
			failed("spawn: there is no nosuch"))
	}
}

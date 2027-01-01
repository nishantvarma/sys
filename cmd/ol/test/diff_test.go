package test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "sys/lib/char"
	"sys/lib/state"
	"sys/lib/tree"
	"sys/lib/tty"
	sysview "sys/lib/view"
)

// The diff: what it shows, and what of it is lit; its keys, s and u, E and X;
// what runs in a terminal, and R; and last its folds, which are lib/view's.

// The diff is what git holds changed in the repository, whichever file cur
// is, in sections, each file, hunk and line a part. A part that names a
// place has it for its id, and the cursor starts on cur's.
func TestDiff(t *testing.T) {
	l := open(t, dirty(t), "note", "diff")
	walk(t, l.tree, []step{
		{"from note", nil, text(
			"outline sys",
			"  section untracked   untracked",
			"    file ? view   view",
			"  section unstaged  +1 −1   unstaged",
			"    file M note  +1 −1   note ◂",
			"      hunk view: a program and its view  +1 −1"+
				"   unstaged#note@2",
			"        same     note:2",
			"        same  Messages   note:3",
			"        same    plain data, a line each   note:4",
			"        del -  to the view  draw, ask"+
				"   unstaged#note@2.4",
			"        add +  to the view  draw, ask, copy   note:5",
			"  section staged  +1 −1   staged",
			"    file M program  +1 −1   program",
			"      hunk line 1  +1 −1   staged#program@1",
			"        del -the data and the cursor"+
				"   staged#program@1.1",
			"        add +the data, the cursor and the selection"+
				"   program:1",
			"diff +2 −2: the repository's changes"+
				", as git says them")},
		{"from program", l.set("program"), text(
			"-     file M note  +1 −1   note ◂",
			"+     file M note  +1 −1   note",
			"-     file M program  +1 −1   program",
			"+     file M program  +1 −1   program ◂")},
	})
}

// What the diff shows after each of these is done where all was committed.
func TestStates(t *testing.T) {
	config(t, "diff.submodule", "log")
	for _, c := range []struct{ do, want string }{
		// nothing done
		{"", text(
			"no change since the last commit",
			"  c5cc061 (HEAD -> main, origin/main) the folder")},
		// a folder of untracked files is one row
		{`mkdir holds; echo "how it shows" >holds/view`, text(
			"untracked",
			"  ? holds/")},
		// a file renamed is one gone and one come
		{"git mv program holds", text(
			"staged  +1 −1",
			"  A holds  +1 −0",
			"  D program  +0 −1")},
		// a submodule is a line, the commit it is at, though the
		// person's git config asks for a log of its commits
		{"git update-index --add --cacheinfo 160000," +
			"$(git rev-parse HEAD),sub; mkdir sub", text(
			"staged  +1 −0",
			"  A sub  +1 −0")},
	} {
		top := sys(t)
		sh(t, top, c.do)
		same(t, c.do, open(t, top, ".", "diff").rows(), c.want)
	}
}

// Unpushed is the commits P would push, as hist names them; s takes none of
// them, nor u any but the newest, where it is no merge, and each says why.
func TestUnpushed(t *testing.T) {
	l := open(t, merged(t), ".", "diff")
	walk(t, all(l.lit, l.rows), []step{
		{"a merge, and the commit it brought", nil, text(
			"unpushed",
			"  b331438 (HEAD -> main) merge: copy",
			"  e3ceac1 (copy) note: copy")},
		{"s on one", l.on("e3ceac1", "s"), text(
			"+ a commit is made already: u undoes only the"+
				" newest, if not pushed",
			"-   e3ceac1 (copy) note: copy",
			"+   e3ceac1 (copy) note: copy ◂")},
		{"u on a merge", l.on("b331438", "u"), text(
			"b331438 (HEAD -> main) merge: copy",
			"a merge, or the first: undo it in a terminal",
			"unpushed",
			"  b331438 (HEAD -> main) merge: copy ◂",
			"  e3ceac1 (copy) note: copy")},
	})
}

// A file that a merge leaves in conflict is unmerged, apart from what it
// took whole, until s marks it resolved, as git add does.
func TestUnmerged(t *testing.T) {
	top := merged(t)
	sh(t, top, `
		git checkout -qb key HEAD^
		sed -i "s/draw, ask/draw, ask, key/" note
		git commit -qam "note: key"
		git checkout -q copy
		git merge -q key || true`)
	l := open(t, top, "note", "diff")
	walk(t, l.rows, []step{
		{"note changed on both branches, program on one", nil, text(
			"unmerged",
			"  U note ◂",
			"staged  +1 −1",
			"  M program  +1 −1")},
		{"s", l.press("s"), text(
			"staged  +5 −1 ◂",
			"  M note  +4 −0",
			"  M program  +1 −1")},
	})
}

// The diff is of the repository cur is in, not the one ol runs in; here a
// worktree of it, whose .git is a file, and the diff hears a git add, a
// commit and a save there too.
func TestWorktree(t *testing.T) {
	top := sys(t)
	sh(t, top, "git worktree add -q --detach ../wt; cd ../wt"+copied)
	l := open(t, top, "../wt/note", "diff")
	walk(t, l.rows, []step{
		{"note changed there", nil, text(
			"unstaged  +1 −1",
			"  M note  +1 −1 ◂")},
		{"git add", l.sh("git -C ../wt add note"), text(
			"- unstaged  +1 −1",
			"+ staged  +1 −1")},
		{"git commit", l.sh("git -C ../wt commit -qm copy"), text(
			"no change since the last commit",
			"  cd14eb5 (HEAD) copy",
			"  c5cc061 (origin/main, main) the folder")},
		{"a save, with nothing changed before", l.sh(
			`echo "  to the program  key" >>../wt/note`), text(
			"unstaged  +1 −0",
			"  M note  +1 −0 ◂")},
	})
}

// What s, u or X would take on the cursor's row is lit, with all it holds;
// and a move that lights another part sends the whole tree, for a host that
// is told the cursor alone does not hear of the light.
func TestLight(t *testing.T) {
	l := open(t, dirty(t), "note", "diff")
	walk(t, l.lit, []step{
		{"on a file, its rows", nil, text(
			"M note  +1 −1",
			"view: a program and its view  +1 −1",
			" ",
			" Messages",
			"   plain data, a line each",
			"-  to the view  draw, ask",
			"+  to the view  draw, ask, copy")},
		{"on a line, its hunk's", l.on("note:5"), text(
			"- M note  +1 −1")},
		{"on a section, its rows", l.on("untracked"), text(
			"untracked",
			"? view")},
		{"after s, the rows of what comes there", l.press("s"), text(
			"unstaged  +1 −1",
			"M note  +1 −1",
			"view: a program and its view  +1 −1",
			" ",
			" Messages",
			"   plain data, a line each",
			"-  to the view  draw, ask",
			"+  to the view  draw, ask, copy")},
	})
}

// s stages what the cursor is on, and u unstages it, whatever the person's
// git config makes of a diff. The cursor stays in its place, on the row
// that comes there.
func TestStage(t *testing.T) {
	// git apply refuses a hunk with no context
	config(t, "diff.context", "0")
	l := open(t, dirty(t), "note", "diff")
	walk(t, l.rows, []step{
		{"a change of each kind", nil, text(
			"untracked",
			"  ? view",
			"unstaged  +1 −1",
			"  M note  +1 −1 ◂",
			"staged  +1 −1",
			"  M program  +1 −1")},
		{"s on a line stages its hunk", l.on("note:5", "s"), text(
			"untracked",
			"  ? view",
			"staged  +2 −2 ◂",
			"  M note  +1 −1",
			"  M program  +1 −1")},
		{"s on what is staged says so", l.press("s"), text(
			"+ staged already: u unstages it")},
		{"u on a hunk unstages it", l.on("staged#note@2", "u"), text(
			"untracked",
			"  ? view",
			"unstaged  +1 −1",
			"  M note  +1 −1",
			"staged  +1 −1",
			"  M program  +1 −1 ◂")},
		{"s on a section stages it all", l.on("untracked", "s"), text(
			"unstaged  +1 −1 ◂",
			"  M note  +1 −1",
			"staged  +2 −1",
			"  M program  +1 −1",
			"  A view  +1 −0")},
		{"u on a section unstages it all", l.on("staged", "u"), text(
			"untracked",
			"  ? view",
			"unstaged  +2 −2 ◂",
			"  M note  +1 −1",
			"  M program  +1 −1")},
		{"stage, said in a message", l.say("stage", "note:5"), text(
			"untracked",
			"  ? view",
			"unstaged  +1 −1",
			"  M program  +1 −1 ◂",
			"staged  +1 −1",
			"  M note  +1 −1")},
		{"a verb it has not", l.say("eat", ""), text(
			"+ no verb eat")},
	})
}

// A change of a file's mode is in no hunk. So s on a line leaves it
// unstaged, the file in both sections, its row in staged named staged#note;
// and s on the mode itself stages the file whole.
func TestMode(t *testing.T) {
	top := sys(t)
	sh(t, top, "chmod +x note"+copied)
	l := open(t, top, "note", "diff")
	walk(t, l.rows, []step{
		{"note changed, and its mode", nil, text(
			"unstaged  +1 −1",
			"  M note  +1 −1 ◂")},
		{"s on a line", l.on("note:5", "s"), text(
			"unstaged",
			"  M note ◂",
			"staged  +1 −1",
			"  M note  +1 −1")},
		{"u on the file staged", l.on("staged#note", "u"), text(
			"unstaged  +1 −1 ◂",
			"  M note  +1 −1")},
		{"s on the mode", l.on("unstaged#note.1", "s"), text(
			"staged  +1 −1 ◂",
			"  M note  +1 −1")},
	})
}

// u unstages a file before the first commit too, where there is none to put
// it back from.
func TestFirst(t *testing.T) {
	top := folder(t, "sys", map[string]string{"note": note})
	sh(t, top, "git init -q; git add note")
	l := open(t, top, "note", "diff")
	walk(t, l.rows, []step{
		{"note staged", nil, text(
			"staged  +5 −0",
			"  A note  +5 −0 ◂")},
		{"u", l.press("u"), text(
			"untracked ◂",
			"  ? note")},
	})
	same(t, "hist", open(t, top, ".", "hist").tree(), text(
		"sys",
		"  waits no commit touched it   hist#1",
		"hist: the repository's commits, as git says them"))
}

// A hunk's head is the declaration it is in, less its parameters.
func TestHunk(t *testing.T) {
	top := sys(t)
	for _, c := range []struct{ line, want string }{
		{"func (t *Term) Draw(n *Node) {", "func (t *Term) Draw"},
		{"func Draw[N any](n N, key func(N)) {", "func Draw[N any]"},
	} {
		sh(t, top, "printf '%s\n' '"+c.line+
			"' ' a node' ' a key' ' a word' ' an ask' >program"+
			"; git commit -qam program; echo ' a size' >>program")
		got := ""
		open(t, top, ".", "diff").each(func(n *tree.Node, _ int) {
			if n.Kind == "hunk" {
				got = n.Text
			}
		})
		same(t, c.line, got, c.want+"  +1 −0")
	}
}

// E stages a hunk as the editor leaves it, here without its row on the
// program; and where git takes none of it, keeps the edit.
func TestEditHunk(t *testing.T) {
	top := sys(t)
	sh(t, top, `
		echo "  to the program  key" >>note
		echo "  to fm  a row" >>note`)
	stubs(t, "spawn", "editor", "pause")
	t.Setenv("TMPDIR", t.TempDir())
	l := open(t, top, "note:7", "diff")
	walk(t, all(l.ran, kept, l.rows), []step{
		{"two rows added to note", nil, text(
			"unstaged  +2 −0",
			"  M note  +2 −0 ◂")},
		{"E stages what the editor leaves", l.press("E"), text(
			"unstaged  +1 −0",
			"  M note  +1 −0 ◂",
			"staged  +1 −0",
			"  M note  +1 −0")},
		{"another git holds the index", l.sh(">.git/index.lock"), ""},
		{"so E keeps the edit", l.press("E"), text(
			"+ pause",
			"+ a hunk kept")},
	})
}

// X asks first, naming what y would take.
func TestAsks(t *testing.T) {
	top := dirty(t)
	for _, c := range []struct{ row, want string }{
		{"note:5", text(
			"diff +2 −2: discard the hunk at note:2? ")},
		{"note", text("diff +2 −2: discard note? ")},
		{"unstaged", text("diff +2 −2: discard all unstaged? ")},
	} {
		l := open(t, top, "program", "diff")
		walk(t, l.says, []step{{c.row, l.on(c.row, "X"), c.want}})
	}
}

// y discards what X asked of, and nothing else, and what the file held, or
// the folder that goes, is in gone.
func TestDiscard(t *testing.T) {
	words, _ := filepath.Abs("../../../sh")
	t.Setenv("PATH", words+":"+os.Getenv("PATH"))
	top := dirty(t)
	sh(t, top, `mkdir "vie*"; echo "a draft" >"vie*/draft"`)
	l := open(t, top, "note", "diff")
	gone := func(name string) string {
		b, _ := os.ReadFile(filepath.Join(l.home,
			".local/state/sys/gone/none", name))
		return string(b)
	}
	was := ""
	walk(t, l.rows, []step{
		{"a change of each kind, and a folder", nil, text(
			"untracked",
			"  ? vie*/",
			"  ? view",
			"unstaged  +1 −1",
			"  M note  +1 −1 ◂",
			"staged  +1 −1",
			"  M program  +1 −1")},
		{"X on a line asks", l.on("note:5", "X"), text(
			"+ discard the hunk at note:2? ")},
		{"a row more is saved to the hunk, no answer", l.sh(
			`echo "  to the program  key" >>note`), ""},
		{"so y is refused", l.press("y"), text(
			"- discard the hunk at note:2? ",
			"+ changed since it was read",
			"- unstaged  +1 −1",
			"-   M note  +1 −1 ◂",
			"+ unstaged  +2 −1",
			"+   M note  +2 −1 ◂")},
		{"any other key is no", l.press("X", "d"), text(
			"- changed since it was read")},
		{"the file is read", func() {
			b, _ := os.ReadFile(filepath.Join(top, "note"))
			was = string(b)
		}, ""},
		{"y discards it", l.press("X", "y"), text(
			"untracked",
			"  ? vie*/",
			"  ? view",
			"staged  +1 −1 ◂",
			"  M program  +1 −1")},
	})
	same(t, "gone after a hunk", gone("note"), was)
	walk(t, l.rows, []step{
		{"the tree", nil, text(
			"untracked",
			"  ? vie*/",
			"  ? view",
			"staged  +1 −1 ◂",
			"  M program  +1 −1")},
		{"vie* is a name, not a pattern", l.on("vie*", "X", "y"), text(
			"untracked",
			"  ? view ◂",
			"staged  +1 −1",
			"  M program  +1 −1")},
	})
	same(t, "gone after a folder", gone("vie*/draft"), text("a draft"))
}

// C, P and A run git's own steps in a terminal, at the top of the repository,
// though ol runs beside it, and the diff hears what each did. u undoes C, till
// P pushes it.
func TestDiffSteps(t *testing.T) {
	stubs(t, "spawn", "editor", "choice", "pause")
	l := open(t, filepath.Dir(dirty(t)), "sys/note", "diff")
	walk(t, all(l.ran, l.rows), []step{
		{"a change of each kind", nil, text(
			"untracked",
			"  ? view",
			"unstaged  +1 −1",
			"  M note  +1 −1 ◂",
			"staged  +1 −1",
			"  M program  +1 −1")},
		{"C commits what is staged", l.press("C"), text(
			"- staged  +1 −1",
			"-   M program  +1 −1",
			"+ unpushed",
			"+   cf3bb8b (HEAD -> main) selection")},
		{"u takes it back to staged", l.on("cf3bb8b", "u"), text(
			"untracked",
			"  ? view",
			"unstaged  +1 −1",
			"  M note  +1 −1",
			"staged  +1 −1 ◂",
			"  M program  +1 −1")},
		{"C commits it again", l.press("C"), text(
			"untracked",
			"  ? view",
			"unstaged  +1 −1",
			"  M note  +1 −1 ◂",
			"unpushed",
			"  cf3bb8b (HEAD -> main) selection")},
		{"P pushes it", l.press("P"), text(
			"- unpushed",
			"-   cf3bb8b (HEAD -> main) selection")},
		{"with nothing changed", l.sh(
			"cd sys; git checkout note; rm view"), text(
			"no change since the last commit",
			"  cf3bb8b (HEAD -> main, origin/main) selection",
			"  c5cc061 the folder")},
		{"u on one pushed", l.on("cf3bb8b", "u"), text(
			"+ a commit is made already: u undoes only the"+
				" newest, if not pushed",
			"-   cf3bb8b (HEAD -> main, origin/main) selection",
			"+   cf3bb8b (HEAD -> main, origin/main) selection"+
				" ◂")},
		{"A amends all the same", l.press("A"), text(
			"unpushed",
			"  b810240 (HEAD -> main) the selection")},
	})
}

// With no spawn to open a terminal, C and E say so, and E keeps no hunk, for
// no one edited it.
func TestNoSpawn(t *testing.T) {
	top, bin := dirty(t), t.TempDir()
	sh(t, bin, "ln -s $(which git) git")
	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv("PATH", bin)
	for _, key := range []string{"C", "E"} {
		l := open(t, top, "note:5", "diff")
		walk(t, all(kept, l.says), []step{{key, l.press(key), text(
			`diff +2 −2: exec: "spawn": executable file not` +
				" found in $PATH")}})
	}
}

// R reads git again, for a change the lens does not hear, here in a folder
// of git's that it does not follow. A move reads nothing, nor does another
// window's cur.
func TestReload(t *testing.T) {
	l := open(t, dirty(t), "note", "diff")
	l.press("FOCUS")()
	walk(t, l.rows, []step{
		{"git told to ignore view", l.sh(
			"echo view >.git/info/exclude"), ""},
		{"a move to another file", l.on("program"), text(
			"-   M note  +1 −1 ◂",
			"+   M note  +1 −1",
			"-   M program  +1 −1",
			"+   M program  +1 −1 ◂")},
		{"another window's cur", func() {
			state.Write(l.state("cur/@2"), l.dir)
		}, ""},
		{"R", l.press("R"), text(
			"- untracked",
			"-   ? view")},
	})
}

// The diff folds as read does, left showing less of the cursor's part, which
// says at its right how much it holds, then going to the one it is in; and l
// shows it again, a level at a time.
func TestFold(t *testing.T) {
	top := sys(t)
	sh(t, top, `sed -i "s/a line/a JSON line/" note`)
	v := sysview.New(nil, "")
	v.In(46, 16)
	v.Draw(open(t, top, "note", "diff").last().Tree, "", nil)
	for _, c := range []struct{ keys, want string }{
		{"", text(
			"  ▾ unstaged  +1 −1",
			"▌   ▾ M note  +1 −1",
			"      ▾ line 1  +1 −1",
			"           view: a program and its view",
			"",
			"           Messages",
			"          -  plain data, a line each",
			"          +  plain data, a JSON line each",
			"             to the view  draw, ask")},
		{"j←", text(
			"  ▾ unstaged  +1 −1",
			"    ▾ M note  +1 −1",
			"▌     ▸ line 1  +1 −1                 6 lines")},
		{"←←", text(
			"  ▾ unstaged  +1 −1",
			"▌   ▸ M note  +1 −1                    1 hunk")},
		{"←←", text(
			"▌ ▸ unstaged  +1 −1                    1 file")},
		{"l", text(
			"▌ ▾ unstaged  +1 −1",
			"    ▸ M note  +1 −1                    1 hunk")},
		{"jl", text(
			"  ▾ unstaged  +1 −1",
			"▌   ▾ M note  +1 −1",
			"      ▸ line 1  +1 −1                 6 lines")},
	} {
		for _, k := range c.keys {
			key := tty.Key{Rune: k}
			if k == '←' {
				key = tty.Key{Name: tty.KLeft}
			}
			v.Handle(key)
		}
		// its rows, without the head and the foot
		rows, lines := []string{}, v.Lines()
		for _, line := range lines[3 : len(lines)-2] {
			row := ""
			for _, r := range line {
				row += r.Text
			}
			rows = append(rows, strings.TrimRight(row, " "))
		}
		got := strings.TrimRight(text(rows...), NL) + NL
		same(t, c.keys, got, c.want)
	}
}

package test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	. "sys/lib/char"
)

// plan is the five lines every sentence below starts from.
var plan = text("buy pear", "TODO call bob", "buy apple", "TODO fix fence",
	"done")

// planned is kinds with plan.md, and the words that change things.
func planned(t *testing.T) memory {
	m := kinds(t)
	scripts(t, m.bin, "X", "carry", "each", "lens", "nouns", "p", "r",
		"running", "s", "seek", "t", "take", "together", "unsaved",
		"walk", "written", "x", "y")
	return m
}

// says runs a sentence as bash does, on a fresh plan: what it printed, what
// it said on stderr and how it ended, then the plan it leaves.
func (m memory) says(t *testing.T, sentence string) string {
	t.Helper()
	at := filepath.Join(m.work, "plan.md")
	os.WriteFile(at, []byte(plan), 0o644)
	got := m.ended(t, "bash", "-c", sentence)
	left, _ := os.ReadFile(at)
	return strings.ReplaceAll(got, m.work+"/", "") + NL + string(left)
}

// done is what says gives for a sentence that ends well: what it printed, and
// the plan it leaves.
func done(out, left string) string {
	return lines("out: "+out, "err: ", "status: 0", left)
}

// refused is what says gives for one that says why not, and leaves the plan.
func refused(why string) string { return lines(failed(why), plan) }

// unsaved writes the texts of files that eds hold unsaved in a window, each
// called by its file's path, with \ for each /, as ed shares it.
func unsaved(t *testing.T, home, window string, held map[string]string) {
	texts := map[string]string{}
	for file, text := range held {
		texts[strings.ReplaceAll(file, "/", `\`)] = text
	}
	plant(t, filepath.Join(home, ".local/state/sys/unsaved", window),
		texts)
}

// TestOpposites: r A | p A changes nothing, whatever A names of a text, and
// p says the address it put.
func TestOpposites(t *testing.T) {
	m := planned(t)
	for _, c := range []struct{ a, says string }{
		{"plan.md", "plan.md"},
		{"plan.md:2,4", "plan.md:2,4"},
		{"plan.md:5", "plan.md:5"},
		{"plan.md:/fence/", "plan.md:4"},
		{"plan.md:/TODO/,/TODO/", "plan.md:2,4"},
	} {
		s := "r " + c.a + " | p " + c.a
		same(t, s, m.says(t, s), done(c.says, plan))
	}
}

// TestSam: sam's loops are a search piped to one verb, which takes each
// address as it was when it began
// (`doc/design/words.md:/A list is lines/`).
func TestSam(t *testing.T) {
	m := planned(t)
	todos := lines("gone/plan.md:2", "gone/plan.md:4")
	for _, c := range []struct{ sam, here, says, left string }{
		{"x/TODO/ d", "s TODO plan.md | X", todos,
			text("buy pear", "buy apple", "done")},
		{"x/TODO/ d", "s TODO | p these >/dev/null; X these",
			todos, text("buy pear", "buy apple", "done")},
		{"g/bob/ d", "s TODO plan.md | grep bob | X", "gone/plan.md:2",
			text("buy pear", "buy apple", "TODO fix fence",
				"done")},
		{"2s/TODO/DONE/",
			"r plan.md:2 | sed s/TODO/DONE/ | p plan.md:2",
			"plan.md:2", text("buy pear", "DONE call bob",
				"buy apple", "TODO fix fence", "done")},
	} {
		same(t, c.sam, m.says(t, c.here), done(c.says, c.left))
	}
}

// TestSentenceInSentence: a verb says the address it ended on, so another
// verb takes it, though the text grew or shrank.
func TestSentenceInSentence(t *testing.T) {
	m := planned(t)
	for _, c := range []struct{ run, out, left string }{
		{"r $(seq 3 | p plan.md:2)", lines("1", "2", "3"),
			text("buy pear", "1", "2", "3", "buy apple",
				"TODO fix fence", "done")},
		{"p $(p plan.md:2,3 buy fig) buy plum", "plan.md:2",
			text("buy pear", "buy plum", "TODO fix fence",
				"done")},
		{"r $(X plan.md:1,4)", lines("buy pear", "TODO call bob",
			"buy apple", "TODO fix fence"), text("done")},
		{"x $(X plan.md) .", "plan.md", plan},
		{"p $(t new.md) buy fig", "new.md", plan},
		{"x $(t drawer/) view", "view/drawer", plan},
		{"x new.md $(t box/)", "box/new.md", plan},
		{"r $(x plan.md box/plan.md):5", "done", ""},
		{"x $(t pear) $(t apple) box", lines("box/pear", "box/apple"),
			plan},
		{"y box/pear plan.md $(t bag/)",
			lines("bag/pear", "bag/plan.md"), plan},
		{"p these $(c -a bag/pear) >/dev/null; X $(r these)",
			"gone/pear", plan},
	} {
		same(t, c.run, m.says(t, c.run), done(c.out, c.left))
	}
}

// TestThis: this is a word where it has to be said, with its line, and - is
// what it was; and a file really called that comes first. A line gone leaves
// this on the one that came up, so said again it takes that one, and never the
// text.
func TestThis(t *testing.T) {
	m := planned(t)
	for _, c := range []struct{ run, out, left string }{
		{"c plan.md:2 >/dev/null; r this", "TODO call bob", plan},
		{"c plan.md:4 >/dev/null; X this; X this; X this", lines(
			"gone/plan.md:4", "gone/plan.md:4", "gone/plan.md:3"),
			text("buy pear", "TODO call bob")},
		{"X plan.md:1,5", "gone/plan.md:1,5", ""},
		{"c view >/dev/null; x plan.md this", "view/plan.md", ""},
		{"c view/plan.md >/dev/null; x this kept.md", "kept.md", plan},
		{"echo mine > this; r this; rm this", "mine", plan},
		{"c plan.md:2 >/dev/null; c view >/dev/null; r -",
			"TODO call bob", plan},
		{"c plan.md:5 >/dev/null; c view >/dev/null; p - buy fig",
			"plan.md:5", text("buy pear", "TODO call bob",
				"buy apple", "TODO fix fence", "buy fig")},
		{"c view >/dev/null; c build >/dev/null; x plan.md -",
			"view/plan.md", ""},
		{"echo mine > ./-; r -; rm ./-", "mine", plan},
		// a word of ours is no address of a file, and is said as it is
		{"c note >/dev/null; ls $PWD/build $PWD/note | p these; " +
			"p marks a; p these:2 b; X these:1 marks; " +
			"r gone/these; c",
			lines("these", "marks", "these:2", "gone/these:1",
				"gone/marks", "build", "b", "note"), plan},
	} {
		same(t, c.run, m.says(t, c.run), done(c.out, c.left))
	}
}

// TestHeldText: r prints what an ed holds unsaved, for that is what you see,
// and p and X change it there too, the file on the disk left as it is, and
// what another holds; and so where ed opened it by a link.
func TestHeldText(t *testing.T) {
	m := planned(t)
	m.run(t, "ln", "-s", "plan.md", "way")
	rows := []struct{ run, out string }{
		{"r plan.md:2", "TODO call ann"},
		{"r plan.md:/ann/", "TODO call ann"},
		{"r plan.md", lines("buy fig", "TODO call ann")},
		{"p plan.md:2 done", "plan.md:2"},
		{"r plan.md", lines("buy fig", "done")},
		{"r plan.md | p plan.md:1", "plan.md:1,2"},
		{"r plan.md", lines("buy fig", "done", "done")},
		{"X plan.md:1,2", ""},
		{"r plan.md", "done"},
		{"p plan.md done", "plan.md"},
		{"r plan.md", "done"},
		{"r build | head -1; r note", lines("#!/bin/sh", "typed")},
		{"unsaved", lines("note", "plan.md")},
	}
	for _, held := range []string{"plan.md", "way"} {
		os.RemoveAll(filepath.Join(m.home,
			".local/state/sys/unsaved"))
		unsaved(t, m.home, "none", map[string]string{
			m.work + "/note":    text("typed"),
			m.work + "/" + held: text("buy fig", "TODO call ann")})
		for _, c := range rows {
			same(t, held+" held: "+c.run, m.says(t, c.run),
				done(c.out, plan))
		}
	}
}

// TestHeldGoes: the eds of a desk end at once, and the text that each held
// goes to gone, beside what is there, by its file's name, a second numbered.
func TestHeldGoes(t *testing.T) {
	m := planned(t)
	const n = 5
	held := map[string]string{}
	var all []string
	for i := range n {
		all = append(all, fmt.Sprint("the text of ", i))
		held[fmt.Sprintf("%s/%d/note", m.work, i)] = text(all[i])
	}
	unsaved(t, m.home, "none", held)
	m.run(t, "bash", "-c", `X build
		for f in "$(c -w unsaved)"/*; do take "$f" & done; wait`)
	same(t, "unsaved", m.run(t, "unsaved"), "")
	same(t, "gone", m.run(t, "bash", "-c", `cd "$(c -w gone)"; ls;
		cat note* | sort`), text(append([]string{"build", "note",
		"note.2", "note.3", "note.4", "note.5"}, all...)...))
}

// TestPiped: X and x read what they act on from a pipe, a line each, a blank
// in a name and all, and do nothing when it brings nothing.
func TestPiped(t *testing.T) {
	m := planned(t)
	for _, c := range []struct{ run, want string }{
		{"(echo my note; echo build) | x view",
			done(lines("view/my note", "view/build"), plan)},
		{"ls -d view/my* | X; ls view | wc -l",
			done(lines("gone/my note", "2"), plan)},
		{"echo view/build: a view says so | x .", done("build", plan)},
		{"s nowhere plan.md | X", refused("X: nothing is named")},
		{"echo nowhere | x view",
			refused("x: it names nothing: nowhere")},
	} {
		same(t, c.run, m.says(t, c.run), c.want)
	}
}

// TestGone: what X and p take is in gone as it was, till they take again, and
// they ask nothing. So put back is undone, and put back again is done again. A
// link comes back a link, a list by its own name, and gone itself is emptied.
func TestGone(t *testing.T) {
	m := planned(t)
	undo := "; r gone/plan.md | p plan.md"
	for _, c := range []struct{ run, left, gone string }{
		{"X plan.md:1,4" + undo, plan, "plan.md"},
		{"X plan.md:1,4" + undo + undo, text("done"), "plan.md"},
		{"p plan.md:1,5 buy fig", text("buy fig"), "plan.md"},
		{"echo buy fig | p plan.md", text("buy fig"), "plan.md"},
		{"X plan.md", "", "plan.md"},
		{"x plan.md gone", "", "plan.md"},
		{"X plan.md; x gone/plan.md .", plan, ""},
		{"t view/plan.md; X view/plan.md plan.md:1,4", text("done"),
			lines("plan.md", "plan.md.2")},
		{"X plan.md:1,4 plan.md", "", lines("plan.md", "plan.md.2")},
		{"t old/; t old/note; X old/note old", plan,
			lines("note", "old")},
		{"t old/; t old/note; X old old/note", plan, "old"},
		{"t box/; t box/note; X this; X this", plan, "note"},
		{"X dirlink; x gone/dirlink .; readlink dirlink >&2",
			plan, ""},
		{"m plan.md; X marks", plan, "marks"},
		{"p these build; p these note", plan, "these"},
		{"X plan.md:1,4; X gone/plan.md", text("done"), ""},
	} {
		m.run(t, "bash", "-c", "X gone")
		same(t, c.run, m.says(t, "("+c.run+") >/dev/null 2>&1; "+
			"ls $(c -a gone)"), done(c.gone, c.left))
	}
}

// TestThese: a verb that takes several takes these as the rows chosen, and y
// and m read a pipe as X does. A list holds whole names, wherever it was made.
func TestThese(t *testing.T) {
	m := planned(t)
	chosen := `these=$(c -w | sed s,/cur/,/these/,); ` +
		`mkdir -p ${these%/*}; ls -d $PWD/notes* $PWD/my* >$these; `
	both := lines("my note", "notes(1)")
	for _, c := range []struct{ run, out string }{
		{"y these view; X view/my* view/notes* >/dev/null",
			lines("view/my note", "view/notes(1)")},
		{"m these", both},
		{"c my note >/dev/null; r ] | sed 1q",
			"view: a program and its view"},
		{"x these view; x view/my* view/notes* .",
			lines("view/my note", "view/notes(1)", both)},
		{"ls my* notes* | y view; X view/my* view/notes* >/dev/null",
			lines("view/my note", "view/notes(1)")},
		{"s TODO plan.md | m", lines("plan.md:2", "plan.md:4")},
		{"cd view; ls ../plan.md README | p these >/dev/null; r these",
			lines("plan.md", "view/README")},
		{"X these >/dev/null; ls $(c -a gone)", both},
	} {
		same(t, c.run, m.says(t, chosen+c.run), done(c.out, plan))
	}
}

// TestNoGuess: a verb that changes things takes an address or refuses, says
// why, and changes nothing, nor any of several where one is wrong; and r says
// why it shows nothing.
func TestNoGuess(t *testing.T) {
	m := planned(t)
	unsaved(t, m.home, "none", map[string]string{
		m.work + "/plum": "", m.work + "/note": text("typed")})
	for _, c := range []struct{ run, why string }{
		{"X", "X: nothing is named"},
		{"X ''", "X: it names nothing: "},
		{"X plan.md:bob", "X: it names nothing: plan.md:bob"},
		{"X plan.md:4,2", "X: it names nothing: plan.md:4,2"},
		{"X plan.md:2:TODO", "X: it names nothing: plan.md:2:TODO"},
		{"X drawer/plan.md", "X: it names nothing: drawer/plan.md"},
		{"cd view; X plan.md", "X: it names nothing: plan.md"},
		{"X plan.md:1 nowhere", "X: it names nothing: nowhere"},
		{"X plan.md:9", "X: it ends at line 5: plan.md:9"},
		{"X plan.md:4,9", "X: it ends at line 5: plan.md:4,9"},
		{"X HEAD", "X: it is no file, folder or line: HEAD"},
		{"X note", "X: ed holds it unsaved: note"},
		{"X these", "X: nothing is named"},
		{"echo plan.md:2 >$(c -a these); X these",
			"X: it is no whole address: plan.md:2"},
		{"c plan.md:/plum/", "c: it names nothing: plan.md:/plum/"},
		{"X plan.md:/bob/,/pear/",
			"X: it names nothing: plan.md:/bob/,/pear/"},
		{"false | y view", "y: nothing is named"},
		{"false | m", "m: nothing is named"},
		{"m plan.md,", "m: it names nothing: plan.md,"},
		{"m %10", "m: it runs, and is no file: %10"},
		{"p plan.md:9 call bob", "p: it ends at line 5: plan.md:9"},
		{"p view call bob", "p: it is no text: view"},
		{"touch wherex; p", "p: put it where?"},
		{"p - call bob", "p: nowhere to go back to"},
		{"x plan.md -", "x: nowhere to go back to"},
		{"false | p plan.md:1", "p: nothing to put"},
		{"r plan.md:0", "r: it names nothing: plan.md:0"},
		{"r plan.md:9", "r: it ends at line 5: plan.md:9"},
		{"chmod -r build; r build", "r: it is not read: build"},
		{"touch whats; t", "t: create what?"},
		{"t plan.md", "t: it is there already: plan.md"},
		{"t gone", "t: it is there already: gone"},
		{"t view/", "t: it is there already: view/"},
		{"t -", "t: it is there already: -"},
		{"t a/b", "t: cannot touch 'a/b': No such file or directory"},
		{"t %-", "t: it is there already: %-"},
		{"t %view/build make", "t: it is no name: %view/build"},
		{"touch top; x", "x: where to?"},
		{"x plan.m", "x: move what to plan.m?"},
		{"false | x view", "x: nothing is named"},
		{"x nowhere view", "x: it names nothing: nowhere"},
		{"x plan.md:2 view", "x: lines go by r, p and X: plan.md:2"},
		{"x plan.md note", "x: it is there already: note"},
		{"x note view", "x: ed holds it unsaved: note"},
		{"x plan.md build note", "x: it is no folder: note"},
		{"x plan.md %11", "x: it is no folder: %11"},
		{"x plan.md build nodir/", "x: it names nothing: nodir/"},
		{"x plan.md https://example.org",
			"x: it is no folder: https://example.org"},
		{"x build plan.md:2", "x: it is no folder: plan.md:2"},
		{"echo call bob | p view", "p: it is no text: view"},
		{"y", "y: where to?"},
		{"y plan.m", "y: copy what to plan.m?"},
		{"y plan.md:2 view", "y: lines go by r, p and X: plan.md:2"},
		{"y %10 view", "y: it runs, and is no file: %10"},
		{"y nowhere view", "y: it names nothing: nowhere"},
		{"y plan.md .", "y: it is there already: plan.md"},
		{"y view view", "y: it cannot hold itself: view"},
	} {
		same(t, c.run, m.says(t, c.run), refused(c.why))
	}
}

// TestNoneGoes: where one of several cannot go none does, and every file is
// where it was, those in gone too. gone is on another disk here, where a move
// is a copy and then a removal, and may stop halfway.
func TestNoneGoes(t *testing.T) {
	m := planned(t)
	disk, err := os.MkdirTemp("/dev/shm", "fr")
	if err != nil {
		t.Skip("no second disk")
	}
	m.home = disk
	plant(t, m.work, map[string]string{"plan.md": plan,
		"shut/box/fig": text("buy fig")})
	m.run(t, "bash", "-c", "chmod -w shut; chmod -r build; X note")
	t.Cleanup(func() {
		m.run(t, "chmod", "-R", "+w", "shut", disk)
		os.RemoveAll(disk)
	})
	const list = "ls -R . $(c -w gone)/.."
	files := m.run(t, "bash", "-c", list)
	for _, c := range []struct{ run, why string }{
		{"X gone/note shut", "X: permission denied: shut"},
		{"x plan.md shut/box view", "x: permission denied: shut/box"},
		{"y plan.md build view", "y: permission denied: build"},
	} {
		same(t, c.run, m.says(t, c.run), refused(c.why))
		same(t, c.run+"; "+list, m.run(t, "bash", "-c", list), files)
	}
}

// TestLink: a link is a thing by its own name, and what it leads to stays; but
// its lines are the text's.
func TestLink(t *testing.T) {
	m := planned(t)
	m.run(t, "bash", "-c", `ln -s plan.md way; ln -s no/where lost
		mkdir view/in; ln -s view/in in`)
	for _, c := range []struct{ run, out, left string }{
		{"X plan.md:1 way:2,4", lines("gone/plan.md:1",
			"gone/plan.md:2,4"), text("done")},
		{"c way; X this", lines("way", "gone/way"), plan},
		{"X lost", "gone/lost", plan},
		{"r in/../README", "view: a program and its view", plan},
	} {
		same(t, c.run, m.says(t, c.run), done(c.out, c.left))
	}
}

// TestAnyName: a name is a name, whatever is in it: a colon, as a time has, a
// letter past ASCII, or a dash first. So is a word that p puts a word.
func TestAnyName(t *testing.T) {
	m := planned(t)
	plant(t, m.work, map[string]string{"é": text("buy fig"),
		"-n": text("buy fig"), "9:30": text("buy pear", "buy: fig")})
	for _, c := range []struct{ run, out string }{
		{"c 9:30", "9:30"},
		{"r 9:30:/fig/", "buy: fig"},
		{"r '9:30:2:buy: fig'", "buy: fig"},
		{"s fig 9:30 | X", "gone/9:30:2"},
		{"p é -n; r é", lines("é", "-n")},
		{"ls 9:30 é | p these >/dev/null; X these",
			lines("gone/9:30", "gone/é")},
		{"X -n", "gone/-n"},
	} {
		same(t, c.run, m.says(t, c.run), done(c.out, plan))
	}
}

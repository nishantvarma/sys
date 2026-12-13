package test

import "testing"

// The history, in the order of its code: what it shows, its steps, and a
// commit.

// On the repository's top the history is a graph of HEAD, origin's branch
// and main, a lane a branch; on a file, the commits that touched it, in
// one.
func TestHistory(t *testing.T) {
	top := merged(t)
	for _, c := range []struct{ at, want string }{
		{".", text(
			"outline sys",
			"  commit ●─╮ b331438 (HEAD -> main) merge: copy"+
				"   b331438",
			"  commit │ ● e3ceac1 (copy) note: copy   e3ceac1",
			"  commit ● │ b991e17 (origin/main) program: the"+
				" selection   b991e17",
			"  commit ●─╯ c5cc061 the folder   c5cc061",
			"history 4: the repository's commits,"+
				" as git says them")},
		{"note", text(
			"outline sys",
			"  commit ● e3ceac1 (copy) note: copy   e3ceac1",
			"  commit ● c5cc061 the folder   c5cc061",
			"history 2: the commits that touched it"+
				", as git says them")},
	} {
		same(t, c.at, open(t, top, c.at, "history").tree(), c.want)
	}
}

// A link's history is that of what it leads to, and its own where that is out
// of the repository.
func TestHistoryLink(t *testing.T) {
	top := sys(t)
	sh(t, top, `
		ln -s note copy
		ln -s /dev/null term
		git add copy term
		git commit -qm "two links"`)
	for _, c := range []struct{ at, want string }{
		{"copy", text("● c5cc061 (origin/main) the folder")},
		{"term", text("● 3ab7a17 (HEAD -> main) two links")},
	} {
		same(t, c.at, open(t, top, c.at, "history").rows(), c.want)
	}
}

// On a commit the diff is what it changed, the history has the cursor on
// its row, and the render says it has none. A commit is a name of it, HEAD,
// or cur's address, its repository and its hash.
func TestCommit(t *testing.T) {
	top := merged(t)
	const hash = "b991e17"
	for _, c := range []struct{ lens, want string }{
		{"diff", text(
			"outline sys",
			"  commit b991e17 (origin/main) program: the"+
				" selection  +1 −1   b991e17 ◂",
			"    file M program  +1 −1   b991e17#program",
			"      hunk line 1  +1 −1   b991e17#program@1",
			"        del -the data and the cursor"+
				"   b991e17#program@1.1",
			"        add +the data, the cursor and the selection"+
				"   b991e17#program@1.2",
			"diff +1 −1: what the commit changed"+
				", as git says it")},
		{"history", text(
			"outline sys",
			"  commit ●─╮ b331438 (HEAD -> main) merge: copy"+
				"   b331438",
			"  commit │ ● e3ceac1 (copy) note: copy   e3ceac1",
			"  commit ● │ b991e17 (origin/main) program: the"+
				" selection   b991e17 ◂",
			"  commit ●─╯ c5cc061 the folder   c5cc061",
			"history 4: the repository's commits,"+
				" as git says them")},
		{"render", text(
			"sys",
			"  waits a commit has no text to read: the diff is"+
				" what it changed   render#1",
			"render: a commit")},
	} {
		l := open(t, top, "", c.lens, hash)
		same(t, c.lens, l.tree(), c.want)
	}
}

// The history reads the newest 300 commits, and says so; here there is one
// more.
func TestHistoryMost(t *testing.T) {
	top := folder(t, "sys", nil)
	sh(t, top, `
		git init -q -b main
		for i in $(seq 301); do
			echo "commit refs/heads/main"
			echo "committer t <t@t> 1765584000 +0000"
			echo "data 0"
		done | git fast-import --quiet`)
	same(t, "301 commits", open(t, top, ".", "history").says(), text(
		"history 300: the repository's newest 300 commits"+
			", as git says them"))
}

// C, A and P run git's own steps in the panel, and the history shows at
// once what each did. Here the panel runs them in place, and is told n and
// then y.
func TestHistorySteps(t *testing.T) {
	stubs(t, "spawn", "editor", "choice", "pause")
	l := open(t, dirty(t), ".", "history")
	walk(t, all(l.ran, l.rows), []step{
		{"a commit that origin has", nil, text(
			"● c5cc061 (HEAD -> main, origin/main) the folder")},
		{"C commits what is staged", l.press("C"), text(
			"● cf3bb8b (HEAD -> main) selection",
			"● c5cc061 (origin/main) the folder")},
		{"P pushes it", l.press("P"), text(
			"● cf3bb8b (HEAD -> main, origin/main) selection",
			"● c5cc061 the folder")},
		{"A amends it, and parts from origin", l.press("A"), text(
			"● b810240 (HEAD -> main) the selection",
			"│ ● cf3bb8b (origin/main) selection",
			"●─╯ c5cc061 the folder")},
		{"so P asks first, and n leaves it", l.press("P"), text(
			"+ choice force?")},
		{"and y forces it", l.press("P"), text(
			"choice force?",
			"choice force?",
			"● b810240 (HEAD -> main, origin/main) the selection",
			"● c5cc061 the folder")},
	})
}

// Enter shows a commit in the panel, with git show.
func TestHistoryShow(t *testing.T) {
	top := merged(t)
	stubs(t, "spawn", "git", "pause")
	l := open(t, top, ".", "history")
	file := open(t, top, "note", "history")
	walk(t, all(l.ran, l.rows), []step{
		{"a branch merged into main", nil, text(
			"●─╮ b331438 (HEAD -> main) merge: copy",
			"│ ● e3ceac1 (copy) note: copy",
			"● │ b991e17 (origin/main) program: the selection",
			"●─╯ c5cc061 the folder")},
		{"the first, before a move", l.press("ENTER"), text(
			"+ git show b331438")},
		{"the one right clicked", l.click("e3ceac1", "note"), text(
			"  git show b331438",
			"+ git show e3ceac1",
			"- │ ● e3ceac1 (copy) note: copy",
			"+ │ ● e3ceac1 (copy) note: copy ◂")},
		{"in a file's history, its change", file.press("ENTER"), text(
			"  git show e3ceac1",
			"+ git show e3ceac1 -- note")},
	})
}

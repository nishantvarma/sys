// steps are the keys of the diff and of hist that run in a terminal (step), at
// the repository's top, for git asks there what a lens cannot: C and A open
// $EDITOR for the message, and P asks whether to force a push, with lease,
// where the branch and its upstream went apart (`sh/push`).
var steps = []binding{
	{"A", "amend", "amend the last commit, in a terminal",
		step("git commit --amend")},
	{"C", "commit", "commit what is staged, in a terminal",
		step("git commit")},
	{"P", "push", "push, in a terminal", step("push")},
}

// steps are the keys of the diff and the history that run in the panel (step),
// at the repository's top, for git asks there what a lens cannot: C and A open
// $EDITOR for the message, and P asks whether to force a push, with lease,
// where the branch and its upstream went apart (`sh/push`).
var steps = []binding{
	{"A", "amend", "amend the last commit, in the panel",
		step("git commit --amend")},
	{"C", "commit", "commit what is staged, in the panel",
		step("git commit")},
	{"P", "push", "push, in the panel", step("push")},
}

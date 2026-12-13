// committed is why s and u do nothing on a commit: they change git's index,
// what the next commit holds, and a commit is made already.
var committed = errors.New("a commit is not the index: s and u stage" +
	" what is not committed")

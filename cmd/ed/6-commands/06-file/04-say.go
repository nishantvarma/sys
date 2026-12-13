// say makes cur the caret's line, as a left click and a save do, but only
// while cur is this file, as e said it: a file a program hands ed, git's
// commit message or ol's hunk, is no place of the user's, and cur stays. m
// recorded the file when e opened it. ed -f knows cur's file and writes it,
// as fm and the lens do, and hears its own word as no news, for it is on that
// line (chase); else c says it.
func (e *editor) say() {
	if e.b.path == "" {
		return
	}
	at := outline.At(e.where(), e.head().line+1)
	if e.curf != "" {
		path, _ := outline.Address(state.Read(e.curf))
		if same(path, e.where()) {
			state.Write(e.curf, at)
		}
		return
	}
	cur, _ := exec.Command("c").Output()
	if same(strings.TrimSpace(string(cur)), e.where()) {
		exec.Command("c", at).Run()
	}
}

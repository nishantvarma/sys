// launch is !: the row's object runs, where it is a program, as c has it
// (`sh/c:/their verbs/`).
func (l *lensing) launch(tree.Key) string {
	at := l.object()
	vs, _ := verbsOf(at)
	has := func(v verb) bool { return v.key == "!" }
	if !slices.ContainsFunc(vs, has) {
		return "no program: " + nameOf(at)
	}
	return why(tree.Start(exec.Command("c", "-x", at, "!")))
}

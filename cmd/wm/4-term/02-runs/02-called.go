// called is the program that a sentence begins with, and in a terminal of
// yours the one that runs there now, the first word of it.
func (p *program) called() string {
	name := cmp.Or(p.is, p.run.Text)
	if desk.Terminal(name) {
		name = p.running()
	}
	name, _, _ = strings.Cut(name, " ")
	return name
}

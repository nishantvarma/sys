// busy is the program that runs in p and would read text as its keys, or ""
// where text may be sent: at your shell's prompt, to a program that talks, and
// to a view, which takes it as a verb (sent).
func (p *program) busy() string {
	name := p.called()
	if p.talks() || p.term == nil && !p.isText() ||
		desk.Terminal(p.run.Text) &&
			name == filepath.Base(os.Getenv("SHELL")) {
		return ""
	}
	return name
}

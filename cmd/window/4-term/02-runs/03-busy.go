// busy is the program that runs in p and would read text as its keys, or ""
// where text may be sent: at a shell's prompt, to a program that t % started
// to be talked to (`cmd/fr/3-verbs/09-type/03-busy.go`), and to a view, which
// takes it as a verb (sent).
func (p *pane) busy() string {
	if p.talks || p.prompting() || p.term == nil && !p.isText() {
		return ""
	}
	return p.running()
}

// busy is the program that runs in p and would read text as its keys, or ""
// where text may be typed: at a shell's prompt, and to a program that t %
// started to be talked to (`cmd/fr/3-verbs/09-type/03-busy.go`).
func (s *fr) busy(p *pane) string {
	if p.talks || s.prompting(p) {
		return ""
	}
	return p.running()
}

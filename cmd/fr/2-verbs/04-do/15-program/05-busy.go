// busy is the program in a pane that would read text as its keys, or "" where
// text may be sent: at a shell's prompt, and to a program that talks.
func (p *pane) busy() string {
	if p.talks() || !p.sentence() && p.program == shell() {
		return ""
	}
	return p.called()
}

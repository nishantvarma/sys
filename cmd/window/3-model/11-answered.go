// answered tells the program the answer to what it asked.
func (a *app) answered(text string, ok bool) {
	a.out.Encode(outline.Msg{Answer: &outline.Answer{Text: text, OK: ok}})
}

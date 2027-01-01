// answered tells the program the answer to what it asked.
func (a *app) answered(text string, ok bool) {
	a.out.Encode(tree.Msg{Answer: &tree.Answer{Text: text, OK: ok}})
}

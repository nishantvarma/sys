// searchSel is *: it searches for the selected text, less the space at its
// ends (inner), so a word w took is found at a line's end too. A word is found
// only whole, not inside a longer one.
func (e *editor) searchSel() {
	a, c := e.inner()
	pat := strings.TrimSuffix(raw(e.b.text(a, c)), "\n")
	if pat == "" {
		return
	}
	e.pat, e.word = pat, isWord(e.b, a, c)
	e.searchNext()
}

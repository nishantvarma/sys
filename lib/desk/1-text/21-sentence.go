// sentence is whether a text is run: it begins with the name of a program, or
// with a $, or it is a window's number (Window). Any other is an address. Each
// first word is looked for once.
func (d *Desk) sentence(text string) bool {
	word, _, _ := strings.Cut(text, " ")
	if _, ok := d.runs[word]; !ok && Window(text) == 0 {
		_, err := exec.LookPath(word)
		d.runs[word] = strings.HasPrefix(word, "$") ||
			err == nil && !strings.Contains(word, "/")
	}
	return d.runs[word] || Window(text) != 0
}

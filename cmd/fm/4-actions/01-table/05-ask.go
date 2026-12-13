// ask asks for a line, unless the verb under way was said with one (told). It
// is "" when none is typed, or the line is given up.
func (m *fm) ask(prompt, def string) string {
	if text := m.text; text != "" {
		m.text = ""
		return text
	}
	if text, ok := m.ui.Ask(prompt, def); ok {
		return text
	}
	return ""
}

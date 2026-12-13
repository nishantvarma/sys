// plumb hands text to click, or with -a to the shell, and does not wait.
func plumb(text string, mode ...string) {
	if text == "" {
		return
	}
	c := exec.Command("click", append(mode, "-")...)
	c.Stdin = strings.NewReader(text)
	outline.Start(c)
}

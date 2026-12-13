// plumb hands text to p, as ed's view does (`cmd/ed/4-view/23-plumb.go`), and
// does not wait.
func plumb(text string, mode ...string) {
	if text == "" {
		return
	}
	c := exec.Command("p", append(mode, "-")...)
	c.Stdin = strings.NewReader(text)
	if c.Start() == nil {
		go c.Wait()
	}
}

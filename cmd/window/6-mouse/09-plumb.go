// plumb hands text, read in folder dir, to click, as ed's view does
// (`cmd/ed/4-view/19-mouse/04-plumb.go`), in the environment env, the window's
// own when it is nil, and does not wait.
func plumb(text, dir string, env []string, mode ...string) {
	if text == "" {
		return
	}
	c := exec.Command("click", append(mode, "-")...)
	c.Stdin = strings.NewReader(text)
	c.Dir, c.Env = dir, env
	outline.Start(c)
}

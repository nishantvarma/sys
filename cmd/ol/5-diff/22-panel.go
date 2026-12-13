// panel runs line, a line of sh, in the panel, in the folder top, with args as
// its "$@", through spawn, which opens it beside where there is no frame. When
// it fails it waits for enter (pause), so that what it said stays. It is why
// spawn did not start, as where no spawn is found.
func panel(top, line string, args ...string) error {
	c := exec.Command("spawn", append([]string{"-t", "sh", "-c",
		`cd "$1" && shift && { ` + line + `; } || pause`, "sh", top},
		args...)...)
	if err := c.Start(); err != nil {
		return err
	}
	go c.Wait() // reaped
	return nil
}

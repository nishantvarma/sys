// opened runs line, a line of sh, in a terminal, in the folder top, with args
// as its "$@", through spawn, which finds the terminal (`sh/spawn`). When it
// fails it waits for enter (pause), so that what it said stays. It is why
// spawn did not start, as where no spawn is found.
func opened(top, line string, args ...string) error {
	return tree.Start(exec.Command("spawn", append([]string{"-t", "sh",
		"-c", `cd "$1" && shift && { ` + line + `; } || pause`, "sh",
		top}, args...)...))
}

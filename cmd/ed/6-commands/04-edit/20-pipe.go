// pipe is |: the selection, or with none the cursor's line, is the input of a
// command of the shell, and what that prints takes its place and is left
// selected. The space at its ends stays, as c leaves it (inner), but lines go
// whole. A command that fails changes nothing, and ed says why. ed waits for
// it, and has its name on the bottom line meanwhile. It is given no terminal
// (Setsid), for ed is on that.
func (e *editor) pipe() {
	line, ok := e.prompt("| ")
	if !ok || strings.TrimSpace(line) == "" {
		return
	}
	a, c := e.inner()
	if e.caret.bare() || e.whole() {
		a, c = pos{a.line, 0}, lineEnd(e.b, c)
	}
	in := raw(e.b.text(a, c))
	var said strings.Builder
	run := exec.Command("sh", "-c", line)
	run.Stdin, run.Stderr = strings.NewReader(in), &said
	run.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	e.msg = "| " + line
	e.draw()
	e.msg = ""
	b, err := run.Output()
	// lines stay lines, and a part of one gains no break
	out := strings.TrimSuffix(string(b), "\n")
	if strings.HasSuffix(in, "\n") && len(b) > 0 {
		out += "\n"
	}
	switch {
	case err != nil:
		e.msg = line + ": " + err.Error()
		if why := strings.TrimSpace(said.String()); why != "" {
			e.msg, _, _ = strings.Cut(why, "\n")
		}
	case out == in:
		e.msg = "no change"
	case out == "":
		e.b.snapshot(e.caret)
		e.b.cut(a, c)
		e.place(a)
	default:
		e.b.snapshot(e.caret)
		end := e.b.over(a, c, runes(out))
		e.caret = taken(a, back(e.b, end))
	}
}

// through is what a command of the shell prints, given in. Lines stay lines,
// and a part of one gains no break. It is given no terminal (Setsid), for ed
// is on that. The error is the first line the command says of it.
func through(line, in string) (string, error) {
	var said strings.Builder
	run := exec.Command("sh", "-c", line)
	run.Stdin, run.Stderr = strings.NewReader(in), &said
	run.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	b, err := run.Output()
	if err != nil {
		why := strings.TrimSpace(said.String())
		why, _, _ = strings.Cut(why, NL)
		return "", errors.New(cmp.Or(why, line+": "+err.Error()))
	}
	out := strings.TrimSuffix(string(b), NL)
	if strings.HasSuffix(in, NL) && len(b) > 0 {
		out += NL
	}
	return out, nil
}

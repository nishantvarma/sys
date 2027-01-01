// told hears a shell say, by OSC 133, that a command begins, C, or ended, D;1,
// and whether the eye is there. At its first prompt one says D too.
func (p *program) told(said string, seen bool) {
	f := strings.Split(said+";0", ";")
	switch {
	case f[0] == "C":
		p.did = &command{runs: true}
	case f[0] == "D" && p.did == nil:
		p.did = &command{seen: true}
	case f[0] == "D" && p.did.runs:
		exit, _ := strconv.Atoi(f[1])
		p.did = &command{exit: exit, seen: seen}
	}
}

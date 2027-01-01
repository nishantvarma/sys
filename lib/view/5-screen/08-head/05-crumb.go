// crumb is the head's steps as a line: soft, a quiet / after each and : after
// the file, and the last bold.
func crumb(way []step) line {
	l := line{ink: (&ink{}).add(" ", "", "", false)}
	last := len(way) - 1
	for i, s := range way {
		l.spots = append(l.spots, spot{l.ink.w, s.id, "c"})
		if i == last {
			l.ink.add(printable(s.name), look.Fore, "", true)
			break
		}
		l.ink.add(printable(s.name), look.Soft, "", false)
		l.ink.add(s.sep, look.Quiet, "", false)
	}
	l.spots[0].x = 0 // the margin is the first one's
	return l
}

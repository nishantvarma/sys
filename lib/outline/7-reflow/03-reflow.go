// Reflow refills the prose that lines from to to touch, counted from 0, in
// the file named name, as Parts reads it. It moves only the line breaks a
// reader ignores, a paragraph's later lines and the lines hung under an
// item's or a row's text, and leaves every other line as written: a head,
// a row's name, a code, a blank line, and a paragraph whose breaks its
// reader reads by (kept). The file then reads the same. A note is read
// whole (Noted). In a program only a comment is prose: the lines with the
// comment mark of line from, taken off and put back (leader), make the
// note, and its reader sees the rest as blank lines. Each paragraph is
// filled first fit (fill) to Measure past the comment's mark and never
// past Wide. Reflow returns lines lo to hi, hi not among them, and out,
// the lines that take their place; out is empty when the prose is filled
// already. The error says the lines hold no prose.
func Reflow(name string, lines []string, from, to int) (lo, hi int,
	out []string, err error) {
	none := errors.New("nothing here to refill")
	if len(lines) == 0 {
		return 0, 0, nil, none
	}
	mark := ""
	if !Noted(name, []byte(lines[0])) {
		if mark = leader(lines[from]); mark == "" {
			return from, from, nil, none
		}
	}
	note := make([]string, len(lines)) // the lines its reader reads
	for i, l := range lines {
		if strings.HasPrefix(l, mark) {
			note[i] = strings.TrimPrefix(l, mark)
		}
	}
	ps, _ := Parts(strings.NewReader(strings.Join(note, "\n")), "")
	right := min(Measure, Wide-width(mark))
	var next []string
	at, touched := 1, false
	for _, s := range stretches(note, ps) {
		if s.first > to+1 || s.end <= from+1 || kept(note, s, mark) {
			continue
		}
		touched = true
		if ls := refill(note, s, right); ls != nil {
			next = append(next, lines[at-1:s.first-1]...)
			for _, l := range ls {
				next = append(next, mark+l)
			}
			at = s.end
		}
	}
	if !touched {
		return from, from, nil, none
	}
	next = append(next, lines[at-1:]...)
	p, q := 0, 0 // the lines the same, at the top and at the bottom
	for p < len(lines) && p < len(next) && lines[p] == next[p] {
		p++
	}
	for q < len(lines)-p && q < len(next)-p &&
		lines[len(lines)-1-q] == next[len(next)-1-q] {
		q++
	}
	return p, len(lines) - q, next[p : len(next)-q], nil
}

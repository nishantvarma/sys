// Frame shows a screen, a string for each row from the top. It writes
// only the rows that differ from the last frame, with the cursor hidden
// while it does, then cursor: where to put the cursor and its shape, or
// "" to leave it hidden. Anything else tty writes over the screen, and a
// resize, makes the next frame whole again (Forget).
func (t *Term) Frame(rows []string, cursor string) {
	var b strings.Builder
	b.WriteString(Civis)
	for i, r := range rows {
		if i < len(t.frame) && t.frame[i] == r {
			continue
		}
		b.WriteString(Goto(i+1, 1) + ClrEol + r)
	}
	t.frame = rows
	b.WriteString(cursor)
	t.Write(b.String())
	t.Flush()
}

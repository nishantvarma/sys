// Prompt asks msg on the bottom line, the cursor after it, and rest after the
// cursor. What is too wide is cut far from the cursor, msg at its start and
// rest at its end, for a line that wraps would scroll the screen. The line is
// the prompt's till the next frame, which is written whole (Forget).
func (t *Term) Prompt(msg, rest string) {
	w, h := t.Size()
	for msg != "" && Width(msg) >= w {
		_, n := utf8.DecodeRuneInString(msg)
		msg = msg[n:]
	}
	at := Width(msg) + 1
	for rest != "" && Width(rest) > w-at {
		_, n := utf8.DecodeLastRuneInString(rest)
		rest = rest[:len(rest)-n]
	}
	t.Write(Goto(h, 1) + ClrEol + Cnorm + msg + rest + Goto(h, at))
	t.Flush()
	t.Forget()
}

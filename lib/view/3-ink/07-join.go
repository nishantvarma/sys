// join puts r at the line's end, in the run before it when they share a look.
func (k *ink) join(r Run) {
	if n := len(k.runs); n > 0 {
		p := &k.runs[n-1]
		was := *p
		was.Text = r.Text
		if was == r {
			p.Text += r.Text
			k.w += tty.Width(r.Text)
			return
		}
	}
	k.put(r)
}

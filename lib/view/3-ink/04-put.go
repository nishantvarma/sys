// put adds r to the line, joined to the run before it when they share a look.
func (k *ink) put(r Run) {
	k.w += tty.Width(r.Text)
	if n := len(k.runs); n > 0 {
		if p := &k.runs[n-1]; p.Color == r.Color &&
			p.Ground == r.Ground && p.Bold == r.Bold &&
			p.Under == r.Under && p.To == r.To {
			p.Text += r.Text
			return
		}
	}
	k.runs = append(k.runs, r)
}

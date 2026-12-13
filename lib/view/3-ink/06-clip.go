func (k *ink) clip(n int) *ink {
	if k.w <= n {
		return k
	}
	var out []Run
	w := 0
	for _, r := range k.runs {
		var b strings.Builder
		for _, c := range r.Text {
			cw := tty.Width(string(c))
			if w+cw > n-1 {
				if n > 0 {
					b.WriteString(tty.Cut)
					w++
				}
				cut := r
				cut.Text = b.String()
				k.runs, k.w = append(out, cut), w
				return k
			}
			b.WriteRune(c)
			w += cw
		}
		r.Text = b.String()
		out = append(out, r)
	}
	k.runs, k.w = out, w
	return k
}

// put puts runs at the line's end.
func (k *ink) put(rs ...Run) *ink {
	for _, r := range rs {
		k.runs = append(k.runs, r)
		k.w += tty.Width(r.Text)
	}
	return k
}

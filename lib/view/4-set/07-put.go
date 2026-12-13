func (t *setter) put(k *ink, p piece) {
	k.add(p.text, p.fg, "", p.bold)
	k.runs[len(k.runs)-1].To = p.to
	if p.under {
		k.under()
	}
}

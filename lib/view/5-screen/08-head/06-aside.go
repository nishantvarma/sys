// aside is the words beside the tree (its Tags), at most n wide: each starts
// with a key, as - a.md:11 does, and a click on it is that key.
func (v *Term) aside(n int) line {
	l := line{ink: &ink{}}
	for _, tag := range v.last.Tags {
		key, _, _ := strings.Cut(tag, " ")
		l.spots = append(l.spots, spot{x: l.ink.w, key: key})
		l.ink.add("  "+printable(tag)+" ", palette.Soft, "", false)
	}
	l.ink.clip(n)
	return l
}

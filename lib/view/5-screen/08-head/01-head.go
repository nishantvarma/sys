// head is the top line: the way down to the cursor (way), cut from the left
// when long, for its end names the place, with … for the one above the first
// shown; and at its right what the program has beside its tree (aside). A
// click on any step is c.
func (v *Term) head(w int) line {
	side := v.aside(w / 2)
	w -= side.ink.w
	way := v.way()
	l := crumb(way)
	for i := 1; l.ink.w > w-1 && i < len(way); i++ {
		way[i-1].name = "…"
		l = crumb(way[i-1:])
	}
	l.ink.clip(w).pad(w, "")
	for _, s := range side.spots {
		l.spots = append(l.spots, spot{x: w + s.x, key: s.key})
	}
	l.ink.put(side.ink.runs...)
	return l
}

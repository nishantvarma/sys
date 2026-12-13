// pictured is the body of a picture: its items laid out as parts and messages
// (sys/picture), drawn in runes and scrolled (scrolled). A note that makes no
// picture says why. A cell names what the picture says stands there.
func (v *Term) pictured(w, room int) []line {
	f, err := picture.New(v.last.Kids)
	if err != nil {
		why := drawing(" "+printable(err.Error()), true)
		why.clip(w).pad(w, "")
		return v.scrolled([]line{{ink: why}}, w, room)
	}
	var lines []line
	for y, p := range f.Runes() {
		k := drawing(" "+printable(p), false).clip(w).pad(w, "")
		lines = append(lines, line{ink: k, spots: parts(f, y, w)})
	}
	return v.scrolled(lines, w, room)
}

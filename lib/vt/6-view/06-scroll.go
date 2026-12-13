// Scroll moves the view n rows back into hist, or forward for n below 0,
// from the live screen, 0, to hist's first row at the most (Above), as
// st's scrollback patch scrolls (kscrollup): the host draws line y of the
// view as Line(y - Back()).
func (t *Term) Scroll(n int) {
	t.back = limit(t.back+n, 0, t.Above())
}

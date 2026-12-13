// beam draws insert's cursor, a bar between runes.
func beam(gtx layout.Context, at image.Point, h int) {
	r := image.Rectangle{Min: at, Max: at.Add(image.Pt(2, h))}
	fill(gtx, r, hex(palette.Fore))
}

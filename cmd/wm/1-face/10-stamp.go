// stamp lays glyph g on on at at: a picture over what is there by its alpha,
// ink in colour to, blended from the ground, from.
func stamp(on *image.RGBA, g *bitmap, at image.Point, to, from color.NRGBA) {
	if g.picture != nil {
		r := g.picture.Rect.Add(at)
		draw.Draw(on, r, g.picture, image.Point{}, draw.Over)
		return
	}
	r := image.Rect(0, 0, g.wide, g.high).Add(at).Intersect(on.Rect)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		px := on.Pix[on.PixOffset(r.Min.X, y):]
		ink := g.cover[3*(g.wide*(y-at.Y)+r.Min.X-at.X):]
		for range r.Dx() {
			px[0] = blend(px[0], to.R, from.R, ink[0])
			px[1] = blend(px[1], to.G, from.G, ink[1])
			px[2] = blend(px[2], to.B, from.B, ink[2])
			px, ink = px[4:], ink[3:]
		}
	}
}

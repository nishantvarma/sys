// stamp inks g with its corner at at, in to on the ground from
func stamp(img *image.RGBA, g *bitmap, at image.Point, to, from [3]uint8) {
	for y := range g.high {
		for x := range g.wide {
			p := at.Add(image.Pt(x, y))
			if !p.In(img.Rect) {
				continue
			}
			o := img.PixOffset(p.X, p.Y)
			ink := g.cover[3*(g.wide*y+x):]
			px := img.Pix[o : o+3]
			for c := range px {
				px[c] = blend(px[c], to[c], from[c], ink[c])
			}
		}
	}
}

// ground is what shows where no group is: the Blit's grey, one pixel in eight.
// It is the same four rows, over and over.
func ground(on *image.RGBA) {
	four := on.Stride * 4
	fill(on, image.Rect(0, 0, on.Rect.Dx(), 4), hex(look.Back))
	for x := 0; x < on.Rect.Dx(); x += 4 {
		on.Set(x, 0, hex(look.Quiet))
		on.Set(x+2, 2, hex(look.Quiet))
	}
	for at := four; at < len(on.Pix); at += four {
		copy(on.Pix[at:], on.Pix[:four])
	}
}

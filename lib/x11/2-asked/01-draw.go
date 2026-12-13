// Draw sends X each run of rows that is not as it was shown last, a few where
// a key was typed. A new picture is sent whole: it comes of a new size, or of
// what was shown being lost (listen).
func (x *window) Draw(pic *image.RGBA) {
	if pic != x.pic { // clear, as no row that is drawn is
		x.pic, x.shown = pic, make([]byte, len(pic.Pix))
	}
	row, high := pic.Stride, pic.Rect.Dy()
	for top, y := 0, 0; y < high; top = y {
		for y < high && !bytes.Equal(pic.Pix[y*row:][:row],
			x.shown[y*row:][:row]) {
			y++
		}
		if y == top {
			y++
			continue
		}
		rows := pic.Pix[top*row : y*row]
		copy(x.shown[top*row:], rows)
		C.put(x.d, x.w, (*C.uint32_t)(unsafe.Pointer(&rows[0])),
			C.int(top), C.int(row/4), C.int(y-top))
	}
	C.XFlush(x.d)
}

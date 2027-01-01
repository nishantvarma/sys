// Draw sends X the rows that are not as they were shown last, from the first
// such row to the last, and then the slots (place). X keeps the picture, and
// shows it again wherever a window that lay over it goes, a slot or another
// program's. A picture of a new size is another one, and is sent whole. The
// room that it is sent from is kept, for a malloc a picture stays with each
// thread that Go ever drew on, 8 MB a full screen.
func (x *window) Draw(pic *image.RGBA, slots map[int]win.Slot) {
	row, top, end := pic.Stride, 0, pic.Rect.Dy()
	if pic != x.pic { // clear, as no row that is drawn is
		if x.pic != nil {
			C.XFreePixmap(x.d, x.kept)
		}
		x.pic, x.shown = pic, make([]byte, len(pic.Pix))
		x.kept = C.XCreatePixmap(x.d, x.w, C.uint(row/4), C.uint(end),
			24)
		x.sent = (*C.uint32_t)(C.realloc(unsafe.Pointer(x.sent),
			C.size_t(len(pic.Pix))))
	}
	same := func(y int) bool {
		at := y * row
		return bytes.Equal(pic.Pix[at:at+row], x.shown[at:at+row])
	}
	for top < end && same(top) {
		top++
	}
	for top < end && same(end-1) {
		end--
	}
	if top < end {
		rows := pic.Pix[top*row : end*row]
		copy(x.shown[top*row:], rows)
		C.put(x.d, x.w, x.kept,
			(*C.uint32_t)(unsafe.Pointer(&rows[0])), x.sent,
			C.int(top), C.int(row/4), C.int(end-top))
	}
	x.place(slots)
	C.XFlush(x.d)
}

// place puts b at x, y, w wide and h high, stretched from its own size,
// and its kids inside it, under its title. Across, each kid is wider by
// an even share of the spare room, and all are as high as b holds; down,
// each is as wide as b holds, and higher by a share.
func (b *box) place(x, y, w, h, depth int, f *Picture) {
	b.x, b.y, b.w, b.h = x, y, w, h
	if len(b.kids) == 0 {
		return
	}
	ix, iy, iw, ih := x+1, y+2, w-2, h-3
	if depth == 0 { // a lane has no title in it
		iy, ih = y+1, h-2
	}
	across := depth%2 == 0
	spare := iw
	if !across {
		spare = ih
	}
	for i, k := range b.kids {
		if i > 0 {
			spare -= f.apart(b.kids, i, across)
		}
		if across {
			spare -= k.w
		} else {
			spare -= k.h
		}
	}
	n := len(b.kids)
	at := ix
	if !across {
		at = iy
	}
	for i, k := range b.kids {
		if i > 0 {
			at += f.apart(b.kids, i, across)
		}
		share := spare / n
		if i < spare%n {
			share++
		}
		if across {
			k.place(at, iy, k.w+share, ih, depth+1, f)
			at += k.w
		} else {
			k.place(ix, at, iw, k.h+share, depth+1, f)
			at += k.h
		}
	}
}

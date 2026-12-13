// size sets b's own size in cells, and its kids', before any is stretched
// to its neighbours. A box is as big as its label and its note; one that
// holds boxes is as big as they are, with its title above them, and they
// are set across at an even depth and down at an odd one. A lane is depth
// 0, so its boxes go across; its label and note stand in the column at
// its left, and a lane that holds no boxes is a bar, with its note in it
// on one line.
func (b *box) size(depth int, f *Picture) {
	if len(b.kids) == 0 && depth == 0 {
		b.lines = wrap(b.note, math.MaxInt)
		b.w, b.h = widest(b.lines...)+4, 3
		return
	}
	if len(b.kids) == 0 {
		b.lines = wrap(b.note, noteW)
		b.w = widest(append(b.lines, b.label)...) + 4
		b.h = len(b.lines) + 3
		return
	}
	across := depth%2 == 0
	w, h := 0, 0
	for i, k := range b.kids {
		k.size(depth+1, f)
		if across {
			if i > 0 {
				w += f.apart(b.kids, i, true)
			}
			w, h = w+k.w, max(h, k.h)
		} else {
			if i > 0 {
				h += f.apart(b.kids, i, false)
			}
			w, h = max(w, k.w), h+k.h
		}
	}
	if depth == 0 {
		b.lines = wrap(b.note, laneW)
		b.w, b.h = w+2, max(h+2, len(b.lines)+3)
		return
	}
	b.w, b.h = max(w+2, runes(b.title())+4), h+3
}

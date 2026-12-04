// label draws txt at x, y on the ground bg
func (v *window) label(
	gtx layout.Context,
	x, y int,
	txt string,
	fg, bg color.NRGBA,
	bold bool,
) {
	k := look{txt, fg, bg, bold, gtx.Dp(unit.Dp(v.text.high))}
	pic, ok := v.drawn[k]
	if !ok {
		if pic, ok = v.pictures[k]; !ok {
			pic = paint.NewImageOp(v.text.image(txt, fg, bg,
				bold, k.high))
			pic.Filter = paint.FilterNearest
		}
		v.drawn[k] = pic
	}
	defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()
	defer clip.Rect{Max: pic.Size()}.Push(gtx.Ops).Pop()
	pic.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}

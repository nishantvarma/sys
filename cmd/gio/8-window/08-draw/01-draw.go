// draw makes a frame: the news, then the input, then what they copied, then
// the picture. It takes only the news that had come when it began, so a shell
// that writes without end cannot starve the frames.
func (v *window) draw(gtx layout.Context) (done bool) {
	for range len(v.news) {
		copied, over := v.s.handle(<-v.news)
		if copied != "" {
			v.clip = copied
		}
		done = done || over
	}
	v.input(gtx)
	v.s.unsee()             // the news and the input are what change it
	if v.s.rang && v.away { // a person here has seen what rang
		v.asks("add,demands_attention")
	}
	v.s.rang = false
	if v.clip != "" {
		gtx.Execute(clipboard.WriteCmd{
			Type: "application/text",
			Data: io.NopCloser(strings.NewReader(v.clip)),
		})
		v.clip = ""
	}

	all := image.Rectangle{Max: gtx.Constraints.Max}
	fill(gtx, all, hex(palette.Back))
	event.Op(gtx.Ops, &v.tag)
	if !v.focused {
		gtx.Execute(key.FocusCmd{Tag: &v.tag})
		v.focused = true
	}
	cw := v.text.cell

	v.hits, v.bars = v.hits[:0], v.bars[:0]
	slots := v.s.frame
	if v.s.hidden {
		panel := func(s slot) bool { return s.Name == v.s.panel }
		slots = slices.DeleteFunc(slices.Clone(slots), panel)
	}
	switch {
	case v.help:
		for y, k := range keyRows() {
			v.line(gtx, k, image.Pt(0, y*gtx.Dp(cellH)))
		}
	case v.s.zoomed:
		v.slot(gtx, v.s.order[v.s.eye].name, all, cw)
	default:
		v.lay(gtx, slots, all, true, cw)
	}
	if v.s.hidden && slices.ContainsFunc(v.s.tabs[v.s.panel],
		func(p *pane) bool { return p.told }) {
		// a terminal printed, and its tab's dot is hidden with it
		dot := (&strip{}).add("•", palette.Accent, "", false)
		v.line(gtx, dot, all.Max.Sub(image.Pt(cw, gtx.Dp(cellH))))
	}
	if p := v.s.order[v.s.eye]; p != v.eyed {
		if v.eyed != nil { // on the first frame, the eye has not moved
			v.warp(p, cw, gtx.Dp(cellH))
		}
		v.was, v.eyed, v.struck = v.eyed, p, gtx.Now
	}
	v.pictures, v.drawn = v.drawn, v.pictures
	clear(v.drawn)
	return
}

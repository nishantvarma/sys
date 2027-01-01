// warp puts the pointer on program p, a cell and a half in from its corner,
// once the eye has gone there, as sh/warp does for tmux's pane. It does not
// when the pointer is on p or its tag already, as a press or a crossing put it
// there, nor while a button is held. In a tab that another program fills the
// pointer goes on unheard, so it is on that as long as that is in sight.
func (v *window) warp(p *program) {
	on, has := v.under(v.s.screen, v.at)
	if v.on != nil && v.s.slot(v.on) != 0 && v.s.seen(v.on) {
		has = v.on
	}
	if v.buttons != 0 || !v.s.seen(p) || has == p ||
		has == nil && on.In != nil && on.Holds(p.run) {
		return
	}
	v.on = p
	v.at = v.bodyOf(p).Min.Add(image.Pt(v.text.cell*3/2, cellH*3/2))
	v.w.Point(v.at)
}

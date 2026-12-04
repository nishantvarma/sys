// warp puts the pointer in pane p, a cell and a half in from its corner, as
// sh/warp does for tmux's pane, once the eye has gone there: not when the
// pointer is in it already, as a press or a crossing put it, nor while a
// button is held. By xdotool, which is given the window by its id, as
// wmctrl is (fullscreen); an error has no line to be said on here
func (v *window) warp(p *pane, cw, h int) {
	x, ok := v.view.(gioapp.X11ViewEvent)
	if !ok || !x.Valid() || p == v.over || v.buttons != 0 {
		return
	}
	for _, hit := range v.hits {
		if hit.p == p {
			at := hit.area.Min.Add(image.Pt(cw*3/2, h*3/2))
			id := fmt.Sprintf("%#x", x.Window)
			go exec.Command("xdotool", "mousemove", "--window", id,
				strconv.Itoa(at.X), strconv.Itoa(at.Y)).Run()
		}
	}
}

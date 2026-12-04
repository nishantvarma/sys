func (v *window) run(w *gioapp.Window) error {
	var ops op.Ops
	v.listen(w.Invalidate)
	for {
		switch e := w.Event().(type) {
		case gioapp.DestroyEvent:
			return e.Err
		case gioapp.ViewEvent:
			v.viewed(e)
		case gioapp.FrameEvent:
			gtx := gioapp.NewContext(&ops, e)
			done := v.draw(gtx)
			e.Frame(gtx.Ops)
			if done {
				w.Perform(system.ActionClose)
			}
		}
	}
}

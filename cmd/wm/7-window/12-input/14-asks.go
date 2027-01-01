// asks asks in the bottom row the line of the tab or the group that has a
// path, or of a new group (desk.Write). One that is wrong is asked again,
// after what is wrong.
func (v *window) asks(path, wrong, line string) {
	v.bottom = nobody()
	v.bottom.ask(wrong, strings.TrimSpace(line), func(is string, _ bool) {
		if v.bottom = nil; is == "" {
			return
		}
		at, err := v.s.edit(func(d *desk.Desk) (desk.Run, error) {
			return d.Write(path, is)
		})
		if err != nil {
			v.asks(path, err.Error()+": ", is)
			return
		}
		v.s.front(v.s.on(at))
	})
}

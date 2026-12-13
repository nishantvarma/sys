// press is a press of button at cell x, y of a view, which hears it as on the
// terminal (`lib/view/7-keys/19-mouse.go`).
func (a *app) press(button, x, y int) {
	k := tty.Key{Name: tty.KMouse, Button: button, X: x + 1, Y: y + 1}
	if a.asking {
		return
	}
	if ev, theirs := a.v.Handle(k); theirs {
		a.send("key", ev)
	}
}

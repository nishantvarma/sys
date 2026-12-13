// del is d: it cuts the selection into the register.
func (e *editor) del() {
	if e.b.last() == 0 && e.b.lineLen(0) == 0 {
		e.halt("") // an empty text has nothing to take
		return
	}
	e.snapshot()
	e.reg = e.cut()
}

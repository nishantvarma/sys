func (e *editor) doSave() {
	if e.b.path == "" {
		e.msg = "no file: cur names nothing ed edits"
		return
	}
	if err := e.b.save(); err != nil {
		e.msg = "save failed: " + err.Error()
		return
	}
	e.msg = "wrote " + e.b.path
	// a save is where ed knows the line is real, so cur follows it. ed -f,
	// which follows cur, says only a click.
	if e.curf == "" {
		e.say()
	}
}

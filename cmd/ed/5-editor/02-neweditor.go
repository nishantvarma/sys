// newEditor is ed on the file at path, from line, or with follows on the one
// cur names, from its line, or on its lines (follow).
func newEditor(path string, line int, follows bool) (*editor, error) {
	e := &editor{slot: state.Slot()}
	if follows || e.slot != "" {
		win, _ := state.Pane()
		if follows {
			e.curf = state.Path("cur", win)
			e.followed = state.Read(e.curf)
		}
		if e.slot != "" {
			e.unsaved = state.Path("unsaved", win)
			e.text = state.Path("text", win)
		}
	}
	if p, l, ok := outline.Note(e.followed); ok {
		path, line = p, l
	}
	b, err := load(path)
	if err != nil {
		return nil, err
	}
	e.swap(b, line)
	e.take(e.followed)
	if follows && path == "" {
		e.msg = "cur names nothing ed edits"
	}
	return e, nil
}

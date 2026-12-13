// this makes cur lines from to to of ed's file, counted from 0. Only an ed
// that follows cur does so, and only while cur is its file, as say does.
func (e *editor) this(from, to int) {
	if e.curf == "" || e.b.path == "" {
		return
	}
	at := outline.At(e.where(), from+1)
	if to > from {
		at += "," + strconv.Itoa(to+1)
	}
	was := state.Read(e.curf)
	if path, _ := outline.Address(was); !state.Same(path, e.where()) {
		return
	}
	if at != was && state.Write(e.curf, at) == nil {
		e.followed = at // its own word, and no news
	}
}

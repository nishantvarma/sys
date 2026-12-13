func (e *editor) toBottom() { e.leave(); e.toLine(pos{e.b.last(), 0}) }

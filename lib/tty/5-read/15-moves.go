// moves is the keys a terminal reports held modifiers on: those that
// move the caret, and delete.
var moves = map[string]bool{KUp: true, KDown: true, KLeft: true,
	KRight: true, KHome: true, KEnd: true, KPgUp: true, KPgDn: true,
	KDel: true}

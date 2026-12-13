// help shows normalKeys, through tty.Help on the terminal and
// outline.Help in a window.
func (e *editor) help() {
	var keys [][2]string
	for _, b := range normalKeys() {
		keys = append(keys, [2]string{b.key, b.desc})
	}
	if e.t == nil {
		outline.Help(e.ui, "ed — keys", keys)
		return
	}
	tty.Help(e.t, "ed — keys", keys)
}

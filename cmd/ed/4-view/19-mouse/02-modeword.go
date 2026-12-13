// modeWord is the key a press on the status line's mode word stands for:
// esc in insert, i otherwise. It is "" anywhere else. x and y count from 1.
func (v *term) modeWord(x, y int) string {
	_, h := v.t.Size()
	if y != h || x > len(v.mode)+1 {
		return ""
	}
	if v.mode == "insert" {
		return tty.KEsc
	}
	return "i"
}

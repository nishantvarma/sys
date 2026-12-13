// Edit is what k does to a line being typed, with the caret at pos: a
// plain editor's keys, along one line (`doc/design/keys.md`). A paste's lines
// are joined by a space. It returns false when k edits no line; shift
// does not, as a line has no selection to grow.
func Edit(line []rune, pos int, k Key) ([]rune, int, bool) {
	switch k.Name {
	case KLeft:
		pos = max(0, pos-1)
	case KRight:
		pos = min(len(line), pos+1)
	case KHome:
		pos = 0
	case KEnd:
		pos = len(line)
	case "C-" + KLeft:
		pos = Word(line, pos, true)
	case "C-" + KRight:
		pos = Word(line, pos, false)
	case KBack:
		if pos > 0 {
			line, pos = slices.Delete(line, pos-1, pos), pos-1
		}
	case "C-" + KBack:
		w := Word(line, pos, true)
		line, pos = slices.Delete(line, w, pos), w
	case KDel:
		if pos < len(line) {
			line = slices.Delete(line, pos, pos+1)
		}
	case "C-" + KDel:
		line = slices.Delete(line, pos, Word(line, pos, false))
	case KPaste:
		in := []rune(strings.ReplaceAll(k.Text, "\n", " "))
		line, pos = slices.Insert(line, pos, in...), pos+len(in)
	case "":
		if !unicode.IsPrint(k.Rune) {
			return line, pos, false
		}
		line, pos = slices.Insert(line, pos, k.Rune), pos+1
	default:
		return line, pos, false
	}
	return line, pos, true
}

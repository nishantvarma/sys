// ReadLine edits a line at the status bar, with msg as the prompt and def
// as the text it starts with. It returns false when the line is cancelled.
// The line takes Edit's keys, and ctrl-v pastes the clipboard.
func ReadLine(t *Term, msg, def string) (string, bool) {
	line := []rune(def)
	pos := len(line)
	show := func() {
		t.Prompt(msg+string(line[:pos]), string(line[pos:]))
	}
	show()
	defer func() {
		t.Write(Civis)
		t.Flush()
	}()
	for {
		k, ok := t.ReadKey()
		if !ok {
			return "", false
		}
		edits := true
		switch k.Name {
		case KEsc, KInt:
			return "", false
		case KEnter:
			return string(line), true
		case KResize: // asked again, where the last line is
		case "C-v":
			k = Key{Name: KPaste, Text: Get(Clipboard)}
			fallthrough
		default:
			line, pos, edits = Edit(line, pos, k)
		}
		if edits {
			show()
		}
	}
}

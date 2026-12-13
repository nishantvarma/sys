// ReadLine edits a line at the status bar, with msg as the prompt and def
// as the text it starts with. It returns false when the line is cancelled.
// The line takes Edit's keys, and ctrl-v pastes the clipboard.
func ReadLine(t *Term, msg, def string) (string, bool) {
	buf := []rune(def)
	pos := len(buf)
	show := func() {
		t.Prompt(msg+string(buf[:pos]), string(buf[pos:]))
	}
	show()
	for {
		k, ok := t.ReadKey()
		if !ok {
			return "", false
		}
		switch {
		case k.Name == KEsc || k.Name == KInt:
			t.Write(Civis)
			t.Flush()
			return "", false
		case k.Name == KEnter:
			t.Write(Civis)
			t.Flush()
			return string(buf), true
		case k.Name == KResize: // asked again, where the last line is
		default:
			if k.Name == "C-v" {
				k = Key{Name: KPaste, Text: Get(Clipboard)}
			}
			line, at, edits := Edit(buf, pos, k)
			if !edits {
				continue
			}
			buf, pos = line, at
		}
		show()
	}
}

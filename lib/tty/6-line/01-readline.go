// ReadLine edits a line at the status bar, with msg as the prompt and def
// as the text it starts with; Tab completes through complete when one is
// given. It returns false when the line is cancelled. The line takes
// Edit's keys, and ctrl-v pastes the clipboard.
func ReadLine(
	t *Term,
	msg string,
	complete func(string) string,
	def string,
) (string, bool) {
	buf := []rune(def)
	pos := len(buf)
	_, h := t.Size()
	defer t.Forget() // the bottom line was the prompt's
	show := func() {
		t.Write(Status(h, msg+string(buf), true))
		t.Write(strings.Repeat(MoveL, len(buf)-pos))
		t.Flush()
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
		case k.Name == KResize:
			_, h = t.Size()
		case k.Name == KTab && complete != nil:
			buf = []rune(complete(string(buf)))
			pos = len(buf)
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

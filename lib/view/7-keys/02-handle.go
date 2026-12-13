// Handle does a key given to the view, as a host gives one. A key the view
// binds acts by its table, vi's j k l being the arrows (bound): one that
// asks a line asks it first (Ask), unless the line came with the key. The
// program hears where the cursor went, and nothing where it stays. Every other
// key is the program's, and so is out with nowhere left to go (outermost), and
// any key at all that answers the program (AskKey). A mouse report is a click
// (mouse), so a host that reads the terminal itself hands the view its clicks
// too.
func (v *Term) Handle(k tty.Key) (outline.Key, bool) {
	if k.Name == tty.KMouse || k.Name == tty.KMouseUp {
		return v.mouse(k)
	}
	name, text := k.Token(), k.Text
	if arrow, ok := vi[name]; ok {
		name, text = arrow, ""
	}
	b, ok := v.bound(name)
	asked := v.asked
	v.asked = false
	if asked || !ok || name == tty.KLeft && v.outermost() {
		return outline.Key{Name: name, Text: text}, true
	}
	if b.ask != "" && text == "" {
		text, _ = v.Ask(b.ask, "")
	}
	to, moved := "", false
	if b.ask == "" || text != "" {
		to, moved = b.act(v, text)
	}
	if !moved {
		v.show(v.status)
		return outline.Key{}, false
	}
	// The cursor stays here till the program draws it there (behind), so
	// a program that draws late hears the next move from here, not from
	// where it drew last.
	v.moveTo(to)
	return outline.Key{Node: to}, true
}

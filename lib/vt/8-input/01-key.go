// Key sends the program a key that types no text, with mods held, as
// st's kpress does: its row in the table, else, for one of ASCII's, its
// rune, typed (Type).
func (t *Term) Key(k Key, mods Mod) {
	if t.mode&modekbdlock != 0 {
		return
	}
	key := t.mode&modeappkeypad != 0
	cursor := t.mode&modeappcursor != 0
	for _, row := range keys {
		switch {
		case row.k != k, row.mod != anymod && row.mod != mods:
		case key && row.appkey < 0, !key && row.appkey > 0:
		case cursor && row.appcursor < 0, !cursor && row.appcursor > 0:
		default:
			t.send([]byte(row.s), true)
			return
		}
	}
	if r, ok := ascii[k]; ok {
		t.Type(r, mods)
	}
}

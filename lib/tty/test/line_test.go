package tty

import "testing"

// A line takes a plain editor's keys: the caret, here ▏, goes a rune, a
// word or to an end, and a rune, a word or a paste goes in or out at it.
func TestEdit(t *testing.T) {
	line, pos := []rune("Its lines ran short"), 19
	for _, c := range []struct {
		k     Key
		want  string
		edits bool
	}{
		{Key{Name: KHome}, "▏Its lines ran short", true},
		{Key{Name: "C-" + KRight}, "Its ▏lines ran short", true},
		{Key{Name: "C-" + KDel}, "Its ▏ran short", true},
		{Key{Name: KEnd}, "Its ran short▏", true},
		{Key{Name: "C-" + KBack}, "Its ran ▏", true},
		{Key{Name: KLeft}, "Its ran▏ ", true},
		{Key{Name: KDel}, "Its ran▏", true},
		{Key{Name: KBack}, "Its ra▏", true},
		{Key{Name: KPaste, Text: "n\nshort"},
			"Its ran short▏", true},
		{Key{Name: "C-" + KLeft}, "Its ran ▏short", true},
		{Key{Rune: 'a'}, "Its ran a▏short", true},
		{Key{Name: KShiftLeft}, "Its ran a▏short", false},
	} {
		var edits bool
		line, pos, edits = Edit(line, pos, c.k)
		got := string(line[:pos]) + "▏" + string(line[pos:])
		if got != c.want || edits != c.edits {
			t.Errorf("%s: %q %t, want %q %t", c.k.Token(), got,
				edits, c.want, c.edits)
		}
	}
}

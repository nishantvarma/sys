package tty

import (
	"reflect"
	"testing"
)

// The bytes a terminal sends decode to the keys a person pressed.
func TestParseKeys(t *testing.T) {
	esc, o := Key{Name: KEsc}, func(r rune) Key { return Key{Rune: r} }
	for _, c := range []struct {
		in   string
		want []Key
		rest string
	}{
		{"\x1bOA", []Key{{Name: KUp}}, ""},
		{"\x1bOxy", []Key{esc, o('O'), o('x'), o('y')}, ""},
		{"\x1bO", nil, "\x1bO"},
		{"\x1b[<0;10;5M", []Key{{Name: KMouse, X: 10, Y: 5}}, ""},
		{"\x1b[<2;3;4m",
			[]Key{{Name: KMouseUp, X: 3, Y: 4, Button: 2}}, ""},
		{"\x1b[M *%", []Key{{Name: KMouse, X: 10, Y: 5}}, ""},
		{"\x1b[M#*%", []Key{{Name: KMouseUp, X: 10, Y: 5, Button: 3}},
			""},
		{"\x1b[M *", nil, "\x1b[M *"},
		{"\x12\x03\r\t", []Key{{Name: "C-r"}, {Name: KInt},
			{Name: KEnter}, {Name: KTab}}, ""},
		{"\x1b[A", []Key{{Name: KUp}}, ""},
		{"\x1b[1;2A\x1b[1;2B\x1b[1;2D", []Key{{Name: KShiftUp},
			{Name: KShiftDown}, {Name: KShiftLeft}}, ""},
		{"\x1b[1;5A\x1b[1;6D", []Key{{Name: "C-UP"},
			{Name: "C-S-LEFT"}}, ""},
		{"\x1b[1;3A", []Key{{Name: KUp}}, ""},
		{"\x1b[H\x1bOF\x1b[1~\x1b[4~", []Key{{Name: KHome},
			{Name: KEnd}, {Name: KHome}, {Name: KEnd}}, ""},
		{"\x1b[1;2H\x1b[5;2~\x1b[3~", []Key{{Name: "S-HOME"},
			{Name: "S-PGUP"}, {Name: KDel}}, ""},
	} {
		got, rest := parseKeys([]byte(c.in))
		if !reflect.DeepEqual(got, c.want) || string(rest) != c.rest {
			t.Errorf("%q: %+v rest %q, want %+v rest %q", c.in,
				got, rest, c.want, c.rest)
		}
	}
}

// A hold given up is Esc O's two keys, a paste as far as it came, or none.
func TestFlushRest(t *testing.T) {
	for _, c := range []struct {
		rest string
		want []Key
	}{
		{"\x1bO", []Key{{Name: KEsc}, {Rune: 'O'}}},
		{"\x1b[200~sh/o:24", []Key{{Name: KPaste, Text: "sh/o:24"}}},
		{"\x1b[1;2", nil},
	} {
		term := &Term{rest: []byte(c.rest)}
		term.flushRest()
		if !reflect.DeepEqual(term.queue, c.want) || term.rest != nil {
			t.Errorf("%q: queue %+v rest %q, want %+v", c.rest,
				term.queue, term.rest, c.want)
		}
	}
}

package outline

import (
	"strings"
	"testing"

	"sys/lib/tty"
)

// y answers a question, and any other key is no. A resize, the eye going
// and coming, a click and a drag are no answer, and it is asked again.
func TestSure(t *testing.T) {
	y, row := Key{Name: "y"}, "/sys/note"
	for _, c := range []struct {
		keys  []Key
		sure  bool
		asked int
	}{
		{[]Key{y}, true, 1},
		{[]Key{{Name: "n"}}, false, 1},
		{[]Key{{Name: tty.KEnter}}, false, 1},
		{[]Key{{Name: tty.KResize}, y}, true, 2},
		{[]Key{{Name: tty.KBlur}, {Name: tty.KFocus}, y}, true, 3},
		{[]Key{{Node: row}, {Name: tty.KEnter, Node: row}, y}, true,
			3},
		{[]Key{{Name: tty.KDrag, Node: row}, {Name: tty.KMouseUp}, y},
			true, 3},
		{nil, false, 1}, // the view is gone
	} {
		v := &shown{keys: c.keys}
		sure := Sure(v, "delete note")
		asked := strings.Repeat(text("delete note? "), c.asked)
		if sure != c.sure || v.asked != asked {
			t.Errorf("%v: %v, asked %q; want %v, %q", c.keys, sure,
				v.asked, c.sure, asked)
		}
	}
}

// A question too long for the line, of 80 columns here, is cut before its
// question mark.
func TestSureLong(t *testing.T) {
	for _, c := range []struct {
		letter      string
		long, stays int
		end         string
	}{
		{"a", 77, 77, "? "},
		{"a", 78, 76, "…? "},
		{"a", 900, 76, "…? "},
		{"名", 78, 38, "…? "}, // two columns each
	} {
		v := &shown{}
		Sure(v, strings.Repeat(c.letter, c.long))
		want := text(strings.Repeat(c.letter, c.stays) + c.end)
		if v.asked != want {
			t.Errorf("%d of %s: asked %q, want %q", c.long,
				c.letter, v.asked, want)
		}
	}
}

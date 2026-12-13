package outline

import (
	"slices"
	"testing"

	"sys/lib/tty"
)

// shown is a view that is no terminal: it hands back keys in turn, and
// keeps each draw, a row a line, with > on the cursor's row.
type shown struct {
	keys  []Key
	draws []string
}

func (s *shown) Draw(n *Node, status string, state []string) {
	d := ""
	for _, r := range n.Kids {
		if r.Cur {
			d += "> " + r.Text + "\n"
		} else {
			d += "  " + r.Text + "\n"
		}
	}
	s.draws = append(s.draws, d)
}

func (s *shown) Ask(string, string) (string, bool) { return "", false }
func (s *shown) Size() (int, int)                  { return 80, 24 }
func (s *shown) Copy(string) error                 { return nil }

func (s *shown) Key() (Key, bool) {
	if len(s.keys) == 0 {
		return Key{}, false
	}
	k := s.keys[0]
	s.keys = s.keys[1:]
	return k, true
}

// TestHelp: a row for each key with words; a landing moves to it, esc closes.
func TestHelp(t *testing.T) {
	v := &shown{keys: []Key{
		{Node: At("ed — keys", 2)}, // lands on space
		{Name: "t"},                // the view's, not a close
		{Name: tty.KEsc},           // closes, drawing nothing more
	}}
	Help(v, "ed — keys", [][2]string{{"h", "left"}, {tty.KUp, ""},
		{" ", "collapse"}, {tty.KInt, "copy"}})
	want := []string{
		"> h      left\n  space  collapse\n  C-c    copy\n",
		"  h      left\n> space  collapse\n  C-c    copy\n",
		"  h      left\n> space  collapse\n  C-c    copy\n",
	}
	if !slices.Equal(v.draws, want) {
		t.Errorf("drew %q, want %q", v.draws, want)
	}
}

// Package tabs is what the words that turn a frame's tabs mean, l's and a
// press's on a tab line (`design/lens`): one meaning, which each host of
// the frame, studio in tmux and gio's window, asks of Turn and carries out
// its own way. A host says what its frame holds; Turn says what to do.
package tabs

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
)

// Slot is a frame's slot as the words see it: its name; its tabs, by name,
// in their order; the one in its place, by its place from 0, of those it
// shows together the one the eye was on last; the one in its place
// before it, -1 for none; and whether the slot is out of sight, as the
// panel hidden is, its place the tab it hid.
type Slot struct {
	Name   string
	Tabs   []string
	Shown  int
	Last   int
	Hidden bool
}

// Do is what a word asks a host to do.
type Do int

const (
	None  Do = iota
	Show     // the tab at Act.Tab of Act.Slot, its slot shown with it
	New      // a terminal in the frame's panel, running Act.Run
	Close    // the tab in Act.Slot's place, the next taking it
	Split    // a terminal as New's, beside the one the panel shows
	Stack    // a terminal as New's, under the one the panel shows
	Join     // the tab at Act.Tab of Act.Slot, with the one it shows
	Break    // the tab in Act.Slot's place, alone in it again
)

// Act is a word's ask of a host: what to do, to which slot and tab, and
// what a new terminal runs, a shell for none.
type Act struct {
	Do   Do
	Slot string
	Tab  int
	Run  []string
}

// Turn is what words ask of a frame's slots, said in the slot named at:
// next and prev, the tab after or before the one shown, round; last, the
// one in its place before it, as Tab asks, or with none the next; a
// number, the tab at that place, from 1, as a tab line counts them; close,
// the one shown, but a slot's only tab stays, for it is the slot; new, a
// terminal running the words after it; and any other word the tab by that
// name, in any slot. A slot shows tabs together by tmux's words for its
// panes, and stack: split, a terminal as new's, beside the one shown,
// and stack, one under it; join, the tab the number or the name after it
// says, with the one its slot shows; and break, the one shown alone again.
// Of tabs shown together, the one shown is the one in the slot's place
// (Slot), and one that ends leaves the rest its room. A slot hidden
// shows again the tab it hid, whatever turns it, but a number, which
// names a place. A word more than these take is refused.
func Turn(slots []Slot, at string, words []string) (Act, error) {
	if len(words) == 0 {
		return Act{}, errors.New("no word")
	}
	word, do := words[0], Show
	switch word {
	case "new":
		return Act{Do: New, Run: words[1:]}, nil
	case "split":
		return Act{Do: Split, Run: words[1:]}, nil
	case "stack":
		return Act{Do: Stack, Run: words[1:]}, nil
	case "join":
		if words = words[1:]; len(words) == 0 {
			return Act{}, errors.New("join: name the tab")
		}
		word, do = words[0], Join
	}
	if len(words) > 1 {
		return Act{}, fmt.Errorf("a word too many: %s", words[1])
	}
	n, err := strconv.Atoi(word)
	place := err == nil
	if !place && (do == Join || !slices.Contains([]string{"next",
		"prev", "last", "close", "break"}, word)) {
		for _, s := range slots {
			if i := slices.Index(s.Tabs, word); i >= 0 {
				return Act{Do: do, Slot: s.Name, Tab: i}, nil
			}
		}
		return Act{}, fmt.Errorf("no tab %s", word)
	}
	i := slices.IndexFunc(slots, func(s Slot) bool { return s.Name == at })
	if i < 0 {
		return Act{}, errors.New("not in a frame's slot: name the tab")
	}
	s := slots[i]
	switch {
	case place && (n < 1 || n > len(s.Tabs)):
		return Act{}, fmt.Errorf("no tab %d of %s: it has %d", n,
			s.Name, len(s.Tabs))
	case place:
		return Act{Do: do, Slot: s.Name, Tab: n - 1}, nil
	case len(s.Tabs) == 0:
		return Act{}, nil
	case s.Hidden:
		return Act{Do: Show, Slot: s.Name, Tab: s.Shown}, nil
	case word == "close" && len(s.Tabs) < 2:
		return Act{}, fmt.Errorf("%s keeps its last tab: it is"+
			" the slot", s.Name)
	case word == "close":
		return Act{Do: Close, Slot: s.Name}, nil
	case len(s.Tabs) < 2:
		return Act{}, nil // one tab: nothing to turn to
	case word == "break":
		return Act{Do: Break, Slot: s.Name}, nil
	case word == "last" && s.Last >= 0 && s.Last < len(s.Tabs) &&
		s.Last != s.Shown:
		return Act{Do: Show, Slot: s.Name, Tab: s.Last}, nil
	}
	d := 1
	if word == "prev" {
		d = len(s.Tabs) - 1
	}
	next := (s.Shown + d) % len(s.Tabs)
	return Act{Do: Show, Slot: s.Name, Tab: next}, nil
}

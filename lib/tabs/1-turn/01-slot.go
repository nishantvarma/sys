// Slot is a frame's slot as the words see it. Tabs are its tabs by name,
// in order. Shown is the tab in its place, counted from 0: of the tabs it
// shows together, the one the eye was on last. Last is the tab in its
// place before it, or -1 for none. Hidden is whether the slot is out of
// sight; then Shown is the tab it hid.
type Slot struct {
	Name   string
	Tabs   []string
	Shown  int
	Last   int
	Hidden bool
}

// Slot is a frame's slot as the words see it, its tabs in the order of its tab
// line. Shown is the tab in its place, counted from 0: of the tabs it shows
// together, the one the eye was on last. Last is the tab in its place before
// it, or -1 for none. Hidden is whether the slot, which is then the panel, is
// out of sight, and then Shown is the tab it hid.
type Slot struct {
	Name          string
	Tabs          []Tab
	Shown, Last   int
	Panel, Hidden bool
}

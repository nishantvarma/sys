// Room is a part of a frame, as fr slots says it to the window: a slot, or,
// with no name, a split into the two rooms in Kids. Weight is its share of
// what it is a part of. Run is what runs in a slot, or empty for a shell, and
// Tabs its tabs, a name and what it runs each, when it has more than one.
// Panel marks the slot of terminals, which a host hides and shows, and Face
// fm's, whose end ends the frame.
type Room struct {
	Name   string `json:"name"`
	Weight int    `json:"weight"`
	Run    string `json:"run,omitempty"`
	Kids   []Room `json:"kids,omitempty"`
	Tabs   []Room `json:"tabs,omitempty"`
	Panel  bool   `json:"panel,omitempty"`
	Face   bool   `json:"face,omitempty"`
}

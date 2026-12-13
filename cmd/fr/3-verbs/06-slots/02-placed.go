// placed is a slot as a host reads it. Weight is its share among the slots
// beside it, and Tabs is set only with more than one. Panel marks the slot
// of terminals a host hides and shows, and Face the slot whose end ends the
// frame.
type placed struct {
	Name   string   `json:"name"`
	Weight int      `json:"weight"`
	Run    string   `json:"run,omitempty"`
	Kids   []placed `json:"kids,omitempty"`
	Tabs   []placed `json:"tabs,omitempty"`
	Panel  bool     `json:"panel,omitempty"`
	Face   bool     `json:"face,omitempty"`
}

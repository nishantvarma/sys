// Asked is what fr asks of gio's window, a line of JSON on its socket:
// the verb (force, hand, panel, read, tab or type), the slot asked of, "." for
// the one with the eye, and the verb's words.
type Asked struct {
	Verb  string   `json:"verb"`
	Slot  string   `json:"slot,omitempty"`
	Words []string `json:"words,omitempty"`
}

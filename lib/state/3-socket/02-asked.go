// Asked is what studio asks of gio's window, a line of JSON on its socket:
// the verb (hand, panel, read, send or tab), the slot asked of, "." for
// the one with the eye, and the verb's words.
type Asked struct {
	Verb  string   `json:"verb"`
	Slot  string   `json:"slot,omitempty"`
	Words []string `json:"words,omitempty"`
}

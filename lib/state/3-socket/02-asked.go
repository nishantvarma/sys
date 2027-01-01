// Asked is what fr asks of sys's window, a line of JSON on its socket: a word
// of fr, and what stands after it; and who asks, by what it was told of its
// name and its card, $FR and $card (`lib/desk/5-run/03-from.go`), and by its
// session, which is a terminal's own.
type Asked struct {
	Word    string   `json:"word"`
	Args    []string `json:"args,omitempty"`
	From    string   `json:"from,omitempty"`
	Card    string   `json:"card,omitempty"`
	Session int      `json:"session,omitempty"`
}

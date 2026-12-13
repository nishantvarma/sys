const (
	pasteStart = "\x1b[200~"
	pasteEnd   = "\x1b[201~"
	// holdMs bounds the wait on a closing marker. Unbounded, a dropped
	// 201~ (a multiplexer detached mid-paste) swallows every later
	// keystroke, Ctrl-C included.
	holdMs = 250
)

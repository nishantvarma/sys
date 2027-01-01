// palette is the colour of each role, and the terminal's own 16, black to
// bright white. Each is #rrggbb, drawn in 24-bit colour, which tmux passes
// on to a terminal that has it.
type palette struct {
	Panel, Fore, Soft, Rule, Accent, Plus, Minus, Quiet, Faint, Link,
	Bar, Gone, Back, Selection,
	Focus string
	ANSI [16]string
}

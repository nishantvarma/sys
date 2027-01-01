// cue is what the name of a tab can say of what runs there: the word that fr
// names has for it, or "" where it is not so, and a colour. A dot is a square
// after the name. Any other is the colour of the name, of the line around its
// group, and of that group's name in the bottom row.
type cue struct {
	word   func(*program) string
	colour string
	dot    bool
}

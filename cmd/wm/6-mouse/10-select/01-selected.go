// selected is a word that a left click selected on terminal p: its cell, and
// cur as the word made it, once c has said it. at.Y counts from the top of
// hist, as output that moves the word up makes hist as much longer.
type selected struct {
	p    *program
	at   image.Point
	word string
	cur  string
}

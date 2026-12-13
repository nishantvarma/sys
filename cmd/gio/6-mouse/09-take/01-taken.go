// taken is a word that a left click took on terminal p: the cell clicked, and
// cur as the word made it, once c has said it. at.Y counts from the top of
// hist, as output that moves the word up makes hist as much longer.
type taken struct {
	p    *pane
	at   image.Point
	word string
	cur  string
}

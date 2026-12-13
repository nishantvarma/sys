// Run is text in one look, as the view draws it. Color and Ground are from the
// palette, "" for the view's own; To is where a link points. A host that is no
// terminal draws a line's runs (Lines).
type Run struct {
	Text, Color, Ground string
	Bold, Under         bool
	To                  string
}

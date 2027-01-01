// Line is one of a text of names: a name, its mark, where the hand put it, the
// shape of the names under it, and its text. One that has no name says the
// shape of the list it stands in.
type Line struct {
	Name  string
	Mark  string // - away, + full
	At    *Place
	Shape string
	Text  string
	Kids  []*Line

	in       string // the blanks before it
	said     string // what an error calls it, line 8
	raw, was string // as it was read, and as that is written
	// fits is which texts it is the kind of, once one is asked (kinds)
	fits func(string) bool
}

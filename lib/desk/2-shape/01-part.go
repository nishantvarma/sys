// Part is a piece of a shape: a word, which is _ or a name, or parts that Op
// joins, | beside and / above one another. Of what is left it takes Pull
// shares, and Least letters or rows at the least: _ is 1 and 1, *2 is 2 and 1,
// >60 is 1 and 60, and :25 is 0 and 25. A _+ is so many places like it.
type Part struct {
	Word, Op    string
	Kids        []*Part
	Mark        string // :25, or >80+, as it is written
	Pull, Least int

	Turn []*Spot // the names poured here, in turn
	Show []*Spot // the first of them that shows, or for a + all that do
	Ats  []Place // a place for each, as many as there is room for
	At   Place   // and all of that
}

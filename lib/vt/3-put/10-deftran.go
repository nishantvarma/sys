// deftran is the letter after ESC ( or its kin, st's tdeftran: the set
// the G it names holds, 0 DEC's graphics or B the USA's, the only two
// st knows.
func (t *Term) deftran(r rune) {
	switch r {
	case '0':
		t.trantbl[t.icharset] = csgraphic0
	case 'B':
		t.trantbl[t.icharset] = csusa
	}
}

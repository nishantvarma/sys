type typeface struct {
	lib    C.FT_Library
	px     float64
	faces  [2]C.FT_Face         // regular, bold
	fonts  map[string]C.FT_Face // for runes the faces lack, by file (font)
	ascent int
	cell   int // a column's width, in whole pixels
	high   int // a row's height
	cache  [2]map[rune]*bitmap
}

type typeface struct {
	lib    C.FT_Library
	px     int
	faces  [2]C.FT_Face         // regular, bold
	fonts  map[string]C.FT_Face // for runes the faces lack, by file (font)
	ascent int
	cell   int // a column's width, in whole pixels
	high   int // a row's height, in dp: px and a quarter more
	cache  [2]map[rune]*bitmap
}

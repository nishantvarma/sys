func newTypeface(px float64, high int, files [2]string) (*typeface, error) {
	t := &typeface{px: px, high: high, fonts: map[string]C.FT_Face{}}
	if C.FT_Init_FreeType(&t.lib) != 0 {
		return nil, errors.New("freetype: cannot start")
	}
	C.FT_Library_SetLcdFilter(t.lib, C.FT_LCD_FILTER_DEFAULT)
	for i, file := range files {
		name := C.CString(file)
		bad := C.FT_New_Face(t.lib, name, 0, &t.faces[i])
		C.free(unsafe.Pointer(name))
		if bad != 0 || C.FT_Set_Char_Size(t.faces[i], 0,
			C.FT_F26Dot6(px*64), 0, 0) != 0 {
			return nil, errors.New("freetype: cannot load " + file)
		}
		t.cache[i] = map[rune]*bitmap{}
	}
	m := t.faces[0].size.metrics
	t.ascent = int(m.ascender+63) >> 6
	if C.glyph(t.faces[0], '0') != 0 {
		return nil, errors.New("freetype: no 0 in " + files[0])
	}
	t.cell = int(t.faces[0].glyph.advance.x+32) >> 6
	return t, nil
}

func newTypeface(px int, files ...string) (*typeface, error) {
	t := &typeface{px: px, high: (5*px + 3) / 4,
		fonts: map[string]C.FT_Face{}}
	if C.FT_Init_FreeType(&t.lib) != 0 {
		return nil, fmt.Errorf("freetype: cannot start")
	}
	C.FT_Library_SetLcdFilter(t.lib, C.FT_LCD_FILTER_DEFAULT)
	for i, file := range files[:2] {
		name := C.CString(file)
		bad := C.FT_New_Face(t.lib, name, 0, &t.faces[i])
		C.free(unsafe.Pointer(name))
		if bad != 0 ||
			C.FT_Set_Pixel_Sizes(
				t.faces[i],
				0,
				C.FT_UInt(px),
			) != 0 {
			return nil, fmt.Errorf(
				"freetype: cannot load %s",
				file,
			)
		}
		t.cache[i] = map[rune]*bitmap{}
	}
	m := t.faces[0].size.metrics
	t.ascent = int(m.ascender+63) >> 6
	if C.glyph(t.faces[0], '0') != 0 {
		return nil, fmt.Errorf("freetype: no 0 in %s", files[0])
	}
	t.cell = int(t.faces[0].glyph.advance.x+32) >> 6
	return t, nil
}

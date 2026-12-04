// font is the font that draws r: the face, or, for a rune it lacks, the
// font fontconfig finds that holds it, opened once; the face again when
// none does, whose box says so
func (t *typeface) font(r rune, bold int) C.FT_Face {
	f := t.faces[bold]
	if C.FT_Get_Char_Index(f, C.FT_ULong(r)) != 0 {
		return f
	}
	var index C.int
	file := C.holder(C.FT_ULong(r), C.int(bold), &index)
	if file == nil {
		return f
	}
	defer C.free(unsafe.Pointer(file))
	name := fmt.Sprint(C.GoString(file), " ", index)
	o, ok := t.fonts[name]
	if !ok {
		if C.FT_New_Face(t.lib, file, C.FT_Long(index), &o) != 0 ||
			C.FT_Set_Pixel_Sizes(o, 0, C.FT_UInt(t.px)) != 0 {
			o = nil // one glyph cannot draw, of fixed sizes say
		}
		t.fonts[name] = o
	}
	if o == nil {
		return f
	}
	return o
}

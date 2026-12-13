// font is the font that draws r: the face, or the font fontconfig finds that
// holds it, opened once: in colour for a rune two columns wide, an emoji, if
// a colour font holds it. When none does, it is the face again, whose box
// shows the rune is missing.
func (t *typeface) font(r rune, bold int) C.FT_Face {
	f := t.faces[bold]
	if C.FT_Get_Char_Index(f, C.FT_ULong(r)) != 0 {
		return f
	}
	var index C.int
	colour := C.bool(tty.Width(string(r)) > 1)
	file := C.holder(C.FT_ULong(r), C.int(bold), colour, &index)
	if file == nil {
		return f
	}
	defer C.free(unsafe.Pointer(file))
	name := fmt.Sprint(C.GoString(file), " ", index)
	o, ok := t.fonts[name]
	if !ok {
		if C.FT_New_Face(t.lib, file, C.FT_Long(index), &o) != 0 ||
			C.FT_Set_Char_Size(o, 0,
				C.FT_F26Dot6(t.px*64), 0, 0) != 0 &&
				C.strike(o, C.int(t.px)) != 0 {
			o = nil // of fixed sizes, and no colour font's
		}
		t.fonts[name] = o
	}
	if o == nil {
		return f
	}
	return o
}

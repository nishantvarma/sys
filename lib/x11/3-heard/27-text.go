// text is a property that is a text, in UTF-8, cut where it has a control
// letter, as the end of a line, or of one of its parts.
func (x *window) text(w C.Window, name string) []string {
	return strings.FieldsFunc(strings.ToValidUTF8(
		string(read[byte](x, w, name, 8)), ""), unicode.IsControl)
}

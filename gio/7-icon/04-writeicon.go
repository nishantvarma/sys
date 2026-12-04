// writeicon writes the icon as a PNG, 128 pixels a side, as a desktop's
// entry takes one
func writeicon(w io.Writer) error {
	return png.Encode(w, drawn(128))
}

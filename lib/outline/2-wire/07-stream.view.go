type stream struct {
	in   *json.Decoder
	out  *json.Encoder
	w, h int
	last *Node
}

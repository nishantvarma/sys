type stream struct {
	in    <-chan Msg // each message read, closed as the view goes
	out   *json.Encoder
	wake  chan struct{} // holds one when Wake was called
	woken bool          // Key returned for it last
	w, h  int
	last  Draw // as the program drew it, whole
}

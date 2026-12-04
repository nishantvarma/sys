// answer does an ask (does), of the slot with the eye where it names
// none, ".", and says what came of it on the connection it came by, a
// line of JSON (state.Reply), which studio waits on
// (`studio/5-verbs/17-ask/02-ask.go`). A studio that gave up and went,
// its connection closed, is done nothing for, as one that never asked
func (s *studio) answer(a *state.Asked, to net.Conn) {
	defer to.Close()
	to.SetReadDeadline(time.Now().Add(time.Millisecond))
	if _, err := to.Read(make([]byte, 1)); !errors.Is(err,
		os.ErrDeadlineExceeded) {
		return
	}
	if a.Slot == "." {
		a.Slot = s.order[s.eye].name
	}
	said, err := s.does(a)
	r := state.Reply{Said: said}
	if err != nil {
		r.Err = err.Error()
	}
	to.SetWriteDeadline(time.Now().Add(time.Second))
	json.NewEncoder(to).Encode(r)
}

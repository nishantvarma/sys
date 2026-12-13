// answer does an ask (does), on the slot with the eye when it names ".", and
// writes what came of it as a line of JSON (state.Reply) on the connection it
// came by, which fr waits on (`cmd/fr/3-verbs/02-ask/01-ask.go`). An
// ask whose fr gave up and closed its connection is not done.
func (s *fr) answer(a *state.Asked, to net.Conn) {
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

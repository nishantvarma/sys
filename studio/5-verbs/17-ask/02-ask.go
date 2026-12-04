// ask puts what a verb asks to the frame's host outside tmux, gio's
// window, on its socket (state.Socket), a line of JSON (state.Asked),
// and takes what it answers there (state.Reply): a slot's history and
// screen, the frame's tabs, a new terminal's name, nothing for another
// thing done, or why not, the error. A program in a slot is told it,
// $STUDIO (state.Slot); one told none, a terminal's shell, asks of the
// slot it is typed in, the one with the eye, ".", as tmux finds a
// shell's by its pane. A window that is gone, or one that does not
// answer in a few seconds, is the error.
func ask(verb, slot string, words ...string) (string, error) {
	if slot == "" {
		slot = "."
	}
	none := errors.New("the window gave no answer")
	c, err := net.Dial("unix", state.Socket())
	if err != nil {
		return "", none
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	var r state.Reply
	if json.NewEncoder(c).Encode(state.Asked{Verb: verb, Slot: slot,
		Words: words}) != nil ||
		json.NewDecoder(c).Decode(&r) != nil {
		return "", none
	}
	if r.Err != "" {
		return "", errors.New(r.Err)
	}
	return r.Said, nil
}

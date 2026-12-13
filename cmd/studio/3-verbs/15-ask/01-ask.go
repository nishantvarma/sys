// ask sends a verb to gio's window as a line of JSON on its socket
// (state.Asked) and returns its answer or error (state.Reply). An empty
// slot, a terminal's shell's, goes as ".", the slot with the eye. A window
// that is gone, or silent for three seconds, gives no answer.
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

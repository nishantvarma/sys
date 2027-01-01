// ask sends a word to sys's window as a line of JSON on its socket
// (state.Asked), with who says it, and returns its answer or error
// (state.Reply). A window that is gone, or silent for three seconds, gives no
// answer, and where there is none the error is noWindow.
func ask(word string, args []string) (string, error) {
	c, err := net.Dial("unix", state.Socket())
	if err != nil {
		return "", noWindow
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	session, _ := unix.Getsid(0)
	var r state.Reply
	if json.NewEncoder(c).Encode(state.Asked{Word: word, Args: args,
		From: os.Getenv("FR"), Card: os.Getenv("card"),
		Session: session}) != nil ||
		json.NewDecoder(c).Decode(&r) != nil {
		return "", errors.New("the window gave no answer")
	}
	if r.Err != "" {
		return "", errors.New(r.Err)
	}
	return r.Said, nil
}

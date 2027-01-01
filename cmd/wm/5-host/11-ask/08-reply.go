// reply writes what came of an ask as a line of JSON, and is done with it.
func reply(to net.Conn, r state.Reply) {
	to.SetWriteDeadline(time.Now().Add(time.Second))
	json.NewEncoder(to).Encode(r)
	to.Close()
}

// Asks is the prompt key k asks a line by, as / asks what to find; "" for a
// key that asks none. A host that reads the line itself asks it there and
// hands it to Handle as the key's text.
func (v *Term) Asks(k tty.Key) string {
	b, _ := v.bound(k.Token())
	return b.ask
}

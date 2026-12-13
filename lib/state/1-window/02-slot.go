// Slot is the frame's slot a program runs in, as $FR names it, empty
// outside a frame. It is taken out of the environment, so that what the
// program starts is in no slot.
func Slot() string {
	s := os.Getenv("FR")
	os.Unsetenv("FR")
	return s
}

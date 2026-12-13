// Slot is the frame's slot a program runs in, as $STUDIO names it, empty
// outside a frame. It is taken out of the environment, so that what the
// program starts is in no slot.
func Slot() string {
	s := os.Getenv("STUDIO")
	os.Unsetenv("STUDIO")
	return s
}

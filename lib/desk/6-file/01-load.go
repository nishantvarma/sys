// Load reads the desk of a window: its text, or what every desk begins as.
func Load(window string) (*Desk, error) {
	d, err := File(state.Path("desk", window))
	if errors.Is(err, fs.ErrNotExist) {
		d, err = File("")
	}
	return d, err
}

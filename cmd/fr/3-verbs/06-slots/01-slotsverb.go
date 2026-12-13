// slotsVerb prints the frame laid out as JSON (tabs.Room), for a host that
// draws it itself, as the window does.
func slotsVerb(args []string) error {
	if len(args) > 1 {
		return errors.New("usage: fr slots [frame]")
	}
	f, err := load(args)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(f.rooms(f.slots))
}

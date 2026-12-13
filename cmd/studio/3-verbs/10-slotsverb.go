// slotsVerb prints the laid-out slots as JSON, for a host that lays the
// frame out itself, as gio does.
func slotsVerb(args []string) error {
	if len(args) > 1 {
		return errors.New("usage: studio slots [frame]")
	}
	f, err := load(args)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(placedOf(f.slots, f.panel,
		f.face()))
}

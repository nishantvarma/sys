// keeps is the refusal to close a slot's last tab, which is the slot.
func keeps(slot string) error {
	return fmt.Errorf("%s keeps its last tab: it is the slot", slot)
}

// Edit has do change the desk of a window, and saves it.
func Edit(window string, do func(*Desk) error) error {
	return Hold(window, func(d *Desk) error {
		if err := do(d); err != nil {
			return err
		}
		return d.Save(window)
	})
}

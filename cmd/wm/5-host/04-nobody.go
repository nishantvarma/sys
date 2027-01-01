// nobody has the eye where no program is in sight, and hears no key.
func nobody() *program {
	return &program{app: newApp(json.NewEncoder(io.Discard)), gone: true}
}

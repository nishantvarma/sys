// load reads the frame named in args, else `cmd/studio/frame`. The path is
// made absolute, for the window keeps it for programs in other folders.
func load(args []string) (*frame, error) {
	note := filepath.Join(root(), "cmd", "studio", "frame")
	if len(args) > 0 {
		note = args[0]
	}
	note, err := filepath.Abs(note)
	if err != nil {
		return nil, err
	}
	src, err := outline.File(note)
	if err != nil {
		return nil, err
	}
	f, err := read(note, outline.Text(bytes.NewReader(src), note))
	if err != nil {
		return nil, err
	}
	f.note, f.src = note, string(src)
	return f, nil
}

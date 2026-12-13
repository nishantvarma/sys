// frameOf is the window of the frame a pane is in, in sight or not.
func frameOf(pane string) (window, error) {
	id, _ := fact(pane, "#{@frame}")
	if id == "" {
		return window{}, errors.New("not in a frame")
	}
	return window{id}, nil
}

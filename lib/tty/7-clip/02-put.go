// Put sets selection sel to text. xclip keeps it, in the background,
// until another program takes the selection. Off X there is none to set.
func Put(sel, text string) error {
	if os.Getenv("DISPLAY") == "" {
		return errors.New("no X display")
	}
	c := exec.Command("xclip", "-selection", sel)
	c.Stdin = strings.NewReader(text)
	if err := c.Run(); err != nil {
		return fmt.Errorf("xclip: %w", err)
	}
	return nil
}

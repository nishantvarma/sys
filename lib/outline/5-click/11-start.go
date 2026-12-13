// Start runs c, what a click or a key asks for, and goes on; c is reaped as it
// ends, or a zombie stays.
func Start(c *exec.Cmd) error {
	err := c.Start()
	if err == nil {
		go c.Wait()
	}
	return err
}

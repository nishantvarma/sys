// start runs c and goes on, and reaps it as it ends, or a zombie stays.
func start(c *exec.Cmd) error {
	err := c.Start()
	if err == nil {
		go c.Wait()
	}
	return err
}

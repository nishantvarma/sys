// watchResize forwards SIGWINCH onto a self-pipe so ReadKey can poll for a
// resize alongside stdin. The forwarder touches only the pipe, never stdin,
// so a suspended child keeps sole ownership of the terminal.
func (t *Term) watchResize() {
	r, w, err := os.Pipe()
	if err != nil {
		return // resize won't wake the loop; keystrokes still redraw
	}
	t.winch, t.wake = r, w
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGWINCH)
	go func() {
		for range ch {
			w.Write([]byte{resized})
		}
	}()
}

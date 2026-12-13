// hangup removes the window's unsaved and text files when ed is hung up or
// told to end, since the unmark the loop defers never runs then (mark). It
// then ends ed by the same signal.
func hangup(files ...string) {
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGHUP, syscall.SIGTERM)
	go func() {
		s := <-c
		for _, f := range files {
			os.Remove(f)
		}
		signal.Reset(s)
		syscall.Kill(os.Getpid(), s.(syscall.Signal))
	}()
}

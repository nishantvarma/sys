// hangup lets go of what ed holds unsaved when ed is hung up or told to end,
// since what the loop defers never runs then (lose). It then ends ed by the
// same signal.
func hangup(unsaved, text string) {
	c := make(chan os.Signal, 1)
	signal.Notify(c, syscall.SIGHUP, syscall.SIGTERM)
	go func() {
		s := <-c
		lose(unsaved, text)
		signal.Reset(s)
		syscall.Kill(os.Getpid(), s.(syscall.Signal))
	}()
}

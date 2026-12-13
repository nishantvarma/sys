// waitInput blocks until stdin has bytes to read, a resize arrived, or ms
// elapsed (ms < 0 waits for ever). It returns resize=true (already drained)
// for the second, quiet=true for the third, ok=false if the terminal is gone.
func (t *Term) waitInput(ms int) (resize, quiet, ok bool) {
	fds := []unix.PollFd{{Fd: int32(t.fd), Events: unix.POLLIN}}
	if t.winch != nil {
		w := unix.PollFd{Fd: int32(t.winch.Fd()), Events: unix.POLLIN}
		fds = append(fds, w)
	}
	for {
		n, err := unix.Poll(fds, ms)
		if err == unix.EINTR { // SIGURG and friends; retry
			continue
		}
		if err != nil {
			return false, false, false
		}
		if n == 0 {
			return false, true, true
		}
		if len(fds) > 1 && fds[1].Revents&unix.POLLIN != 0 {
			var b [64]byte
			n, _ := t.winch.Read(b[:]) // drain, coalescing a burst
			if bytes.IndexByte(b[:n], resized) >= 0 {
				t.Forget() // what was shown may have moved
			}
			return true, false, true
		}
		if fds[0].Revents != 0 {
			return false, false, true
		}
	}
}

// ended is whether a desk that quits has: each window has gone, and so have
// their programs, or it is five seconds since the last. To hang up then would
// cut one short that still writes what it holds. A splash was not asked, and
// nobody waits for it.
func (s *host) ended() bool {
	return len(s.within(desk.Run{})) == 0 &&
		(time.Since(s.since) > 5*time.Second ||
			!slices.ContainsFunc(s.left, func(process int) bool {
				return process != 0 &&
					syscall.Kill(process, 0) == nil
			}))
}

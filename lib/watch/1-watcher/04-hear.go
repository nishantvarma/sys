// hear calls wake at each change, once for those that come together, but not
// while the program's tab is out of sight (unseen). So no one works where no
// one looks, and nothing is missed, for a program that is woken reads the
// files again, and not the news of them.
func hear(fd int, said string, wake func()) {
	buf := make([]byte, 4096)
	for {
		if n, err := unix.Read(fd, buf); err != nil || n <= 0 {
			return
		}
		if !unseen(said) {
			wake()
		}
	}
}

// Pane is the pane a program runs in: its window, by which state is kept,
// and whether it is the pane being looked at, the eye. A program asks
// once, at start, and after that keeps the eye by focus keys.
// The window is c's to say, as the file it keeps cur in
// (`sh/c:/the file that cur is in/`): none outside tmux, else the frame's,
// $FR_WINDOW, else the pane's. That name stays in the environment, so
// that a verb run by what the program starts asks the frame
// (`cmd/fr/3-verbs/02-ask/01-ask.go`). Outside tmux the eye is here;
// in tmux it is the active pane of its own window, so a frame's tab out
// of sight, in a window not its frame's, is no eye until shown.
func Pane() (window string, eye bool) {
	out, err := exec.Command("c", "-w").Output()
	window = filepath.Base(strings.TrimSpace(string(out)))
	if err != nil {
		window = "none"
	}
	p := os.Getenv("TMUX_PANE")
	if p == "" {
		return window, true
	}
	out, err = exec.Command("tmux", "display", "-t", p, "-p",
		"#{window_id} #{pane_active}").Output()
	f := strings.Fields(string(out))
	if err != nil || len(f) != 2 {
		return window, true
	}
	return window, f[0] == window && f[1] == "1"
}

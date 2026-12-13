// Path is where a window's state of a kind is kept: Path("cur", "@3") is
// ~/.local/state/sys/cur/@3, the file `sh/c` keeps for window @3.
func Path(kind, window string) string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "state", "sys", kind, window)
}

// paneNumber is the number in a pane's id, %12's 12: tmux's creation order.
func paneNumber(id string) int {
	n, _ := strconv.Atoi(strings.TrimPrefix(id, "%"))
	return n
}

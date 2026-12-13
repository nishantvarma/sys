// bar is a slot's tab line in tmux's styles, as sys/view draws one
// (`lib/view/6-bar/01-bar.go:/func Bar/`): each tab a button, the one shown in
// a chip. The panel's line ends in + and, with a tab to spare, ×, so the
// panel has a line for one tab too.
func bar(names []string, shown int, panel bool) string {
	if len(names) < 2 && !panel {
		return ""
	}
	var b strings.Builder
	b.WriteString(" ")
	button := func(n int, chip string) {
		fmt.Fprintf(&b, "#[range=control|%d]%s#[norange]", n, chip)
	}
	soft := func(s string) string {
		return fmt.Sprintf("#[fg=%s] %s #[default]", palette.Soft, s)
	}
	for i, n := range names {
		chip := soft(n)
		if i == shown {
			chip = fmt.Sprintf("#[fg=%s,bg=%s,bold] %s #[default]",
				palette.Fore, palette.Rule, n)
		}
		if i >= tabButtons {
			b.WriteString(chip)
			continue
		}
		button(i, chip)
	}
	if panel {
		button(newButton, soft("+"))
		if len(names) > 1 {
			button(closeButton, soft("×"))
		}
	}
	return b.String()
}

// Terminal is whether a text is a shell of yours.
func Terminal(text string) bool { return strings.HasPrefix(text, "$SHELL") }

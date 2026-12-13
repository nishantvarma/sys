// Write buffers s for the terminal, and Flush sends what is buffered.
func (t *Term) Write(s string) { t.out.WriteString(s) }

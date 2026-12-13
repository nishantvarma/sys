// wordFwd lands on the start of the next word (or punctuation run).
func wordFwd(b *buffer, p pos) pos { return toWord(b, p, wordAfter) }

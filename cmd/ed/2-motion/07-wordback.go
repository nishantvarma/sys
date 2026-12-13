// wordBack lands on the start of the current or previous word.
func wordBack(b *buffer, p pos) pos { return toWord(b, p, wordBefore) }

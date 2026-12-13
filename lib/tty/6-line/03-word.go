// Word is where a word step takes a caret at pos in line, as a plain
// editor's ctrl and an arrow do: back to the start of the word it is in,
// or of the one before, or on past the word it is in and the blanks after
// it, to the next one's start; never past the line's ends.
func Word(line []rune, pos int, back bool) int {
	if back {
		for pos > 0 && Class(line[pos-1]) == Blank {
			pos--
		}
		if pos > 0 {
			c := Class(line[pos-1])
			for pos > 0 && Class(line[pos-1]) == c {
				pos--
			}
		}
		return pos
	}
	if pos < len(line) {
		c := Class(line[pos])
		for pos < len(line) && Class(line[pos]) == c {
			pos++
		}
	}
	for pos < len(line) && Class(line[pos]) == Blank {
		pos++
	}
	return pos
}

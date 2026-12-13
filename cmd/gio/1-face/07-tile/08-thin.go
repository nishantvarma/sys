// thin is how many pixels across a light line is: an eighth of the cell.
func (b *bitmap) thin() int { return max(1, (b.wide+4)/8) }

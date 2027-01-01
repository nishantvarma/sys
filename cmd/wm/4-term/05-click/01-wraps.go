// wraps is whether what a program wrote on row goes on in the next one.
func wraps(row []vt.Cell) bool { return row[len(row)-1].Attr&vt.Wrap != 0 }

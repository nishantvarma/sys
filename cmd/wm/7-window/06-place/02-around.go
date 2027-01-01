// around is a place with the air around it, where a line may stand: a letter
// at either side, and five pixels over it and under it.
func (v *window) around(p desk.Place) image.Rectangle {
	r, air := v.body(p), image.Pt(v.text.cell, 5)
	return image.Rectangle{Min: r.Min.Sub(air), Max: r.Max.Add(air)}
}

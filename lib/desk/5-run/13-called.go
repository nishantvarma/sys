// Called is a name as fr finds it from anywhere (spot.called).
func (d *Desk) Called(r Run) string { return d.tree().called(r) }

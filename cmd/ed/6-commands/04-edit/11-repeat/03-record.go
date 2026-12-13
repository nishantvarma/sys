// record is Q: it starts a change of many keys, and ends it, so that . says
// them all again (keep). Each key does its work meanwhile, and u undoes them
// one at a time. A replay stops where a key of it finds nothing (halt).
func (e *editor) record() { e.recording = !e.recording }

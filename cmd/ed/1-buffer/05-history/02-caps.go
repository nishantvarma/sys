// undoDepth and undoRows cap history by edits and by the rows its
// snapshots hold. A snapshot costs a pointer per line, so the row cap
// bounds a big file's history, at the cost of depth.
const (
	undoDepth = 256
	undoRows  = 1 << 20 // ~24 MB of spine
)

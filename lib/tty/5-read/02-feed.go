// Feed queues ks to be read next, ahead of anything already waiting, as
// though typed again.
func (t *Term) Feed(ks []Key) { t.queue = slices.Concat(ks, t.queue) }

func (k *ink) under() *ink {
	k.runs[len(k.runs)-1].Under = true
	return k
}

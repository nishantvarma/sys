var chosen = func() palette {
	if p, ok := palettes[os.Getenv("SYS_LOOK")]; ok {
		return p
	}
	return dark
}()

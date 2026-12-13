var chosen = func() palette {
	if p, ok := palettes[os.Getenv("SYS_PALETTE")]; ok {
		return p
	}
	return dark
}()

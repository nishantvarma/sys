func tookInterrupt() bool {
	select {
	case <-interrupt:
		return true
	default:
		return false
	}
}

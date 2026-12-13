// why is an act's word on err: why it did not, or nothing where it did.
func why(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

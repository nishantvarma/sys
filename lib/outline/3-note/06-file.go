// File is what the file at p holds, when it is text a person types and so
// a note: a regular file of at most Big with no zero byte in it. The error
// says why not. It stats first, so a fifo or a device is never opened and
// a file too big is never read.
func File(p string) ([]byte, error) {
	fi, err := os.Stat(p)
	if err != nil {
		return nil, err
	}
	switch {
	case !fi.Mode().IsRegular():
		return nil, fmt.Errorf("%s: not a regular file", p)
	case fi.Size() > Big:
		return nil, fmt.Errorf("%s: over a megabyte", p)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	if bytes.IndexByte(b, 0) >= 0 {
		return nil, fmt.Errorf("%s: binary, a zero byte in it", p)
	}
	return b, nil
}

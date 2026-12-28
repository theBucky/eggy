package delta

import "errors"

var errCorrupt = errors.New("The delta is corrupt.")

type reader struct {
	rest []byte
}

func (r *reader) take(length uint64) ([]byte, error) {
	if length > uint64(len(r.rest)) {
		return nil, errCorrupt
	}

	taken := r.rest[:length]
	r.rest = r.rest[length:]

	return taken, nil
}

// uint reads a little-endian integer.
func (r *reader) uint(size uint64) (uint64, error) {
	content, err := r.take(size)
	if err != nil {
		return 0, err
	}

	var value uint64
	for index, part := range content {
		value |= uint64(part) << (8 * index)
	}

	return value, nil
}

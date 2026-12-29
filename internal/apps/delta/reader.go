package delta

import "errors"

var errCorrupt = errors.New("The delta is corrupt.")

type reader struct {
	rest []byte
	err  error
}

func (r *reader) take(length uint64) []byte {
	if length > uint64(len(r.rest)) {
		r.rest, r.err = nil, errCorrupt

		return nil
	}

	taken := r.rest[:length]
	r.rest = r.rest[length:]

	return taken
}

func (r *reader) uint(size uint64) uint64 {
	var value uint64
	for index, part := range r.take(size) {
		value |= uint64(part) << (8 * index)
	}

	return value
}

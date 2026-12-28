package delta

import "encoding/binary"

func offset(content []byte) int64 {
	raw := binary.LittleEndian.Uint64(content)
	magnitude := int64(raw &^ (1 << 63))

	if raw>>63 == 1 {
		return -magnitude
	}

	return magnitude
}

// bspatch applies Sparkle's BSDIFN40 variant of bsdiff, which leaves its blocks uncompressed and
// puts the whole diff block before the extra block.
func bspatch(old, patch []byte) ([]byte, error) {
	if len(patch) < 32 || string(patch[:8]) != "BSDIFN40" {
		return nil, errCorrupt
	}

	header, body := patch[:32], patch[32:]
	controlLength, size := offset(header[8:]), offset(header[24:])

	if controlLength < 0 || controlLength > int64(len(body)) || size != int64(len(body))-controlLength {
		return nil, errCorrupt
	}

	control, blocks := body[:controlLength], body[controlLength:]

	type step struct{ add, copy, from int64 }
	var steps []step
	var added int64

	for at, from := int64(0), int64(0); at < size; control = control[24:] {
		if len(control) < 24 {
			return nil, errCorrupt
		}

		add, copied := offset(control), offset(control[8:])
		if add < 0 || add > size-at || copied < 0 || copied > size-at-add {
			return nil, errCorrupt
		}

		steps = append(steps, step{add, copied, from})
		at += add + copied
		added += add
		from += add + offset(control[16:])
	}

	diff, extra := blocks[:added], blocks[added:]
	patched := make([]byte, 0, size)

	for _, step := range steps {
		for index, change := range diff[:step.add] {
			if at := step.from + int64(index); at >= 0 && at < int64(len(old)) {
				change += old[at]
			}

			patched = append(patched, change)
		}

		patched = append(patched, extra[:step.copy]...)
		diff, extra = diff[step.add:], extra[step.copy:]
	}

	return patched, nil
}

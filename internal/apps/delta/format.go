package delta

import (
	"bytes"
	"crypto/sha1"
	"encoding/binary"
	"hash"
	"hash/crc32"
)

type format struct {
	namesDate  bool
	hashesSize bool
	newSum     func() hash.Hash
	folderSum  []byte
}

var formats = map[uint64]format{
	3: {newSum: sha1.New, folderSum: bytes.Repeat([]byte{0xdd}, sha1.Size)},
	4: {newSum: newCRC, namesDate: true, hashesSize: true},
}

// Sparkle hashes a CRC-32 as 8 little-endian bytes.
type crcSum struct {
	hash.Hash32
}

func newCRC() hash.Hash {
	return crcSum{crc32.NewIEEE()}
}

func (c crcSum) Sum(b []byte) []byte {
	return binary.LittleEndian.AppendUint64(b, uint64(c.Sum32()))
}

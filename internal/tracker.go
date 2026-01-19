package internal

import (
	"encoding/base64"
	"encoding/binary"
	"math/bits"
)

// Tracker represent a number of booleans. A fancy []bool
// First byte represent the number of unused bits at the last byte
type Tracker []byte

func NewTracker(contentSize uint64, chunkSize uint64) Tracker {
	l := contentSize / chunkSize / 8
	if l*chunkSize*8 < contentSize {
		l++
	}
	b := make(Tracker, l+8)
	binary.LittleEndian.PutUint64(b[:8], contentSize)
	return b
}

func (o Tracker) Length() int {
	if len(o) < 8 {
		return 0
	}
	return (len(o) - 8) * 8
}

func (o Tracker) IsSet(num int) bool {
	i := num/8 + 8
	if len(o) <= i {
		return false
	}
	return o[i]>>(num%8)&1 > 0
}

func (o Tracker) Set(num int) {
	i := num/8 + 8
	if len(o) <= i {
		return
	}
	o[i] = o[i] | 1<<(num%8)
}

func (o Tracker) Unset(num int) {
	i := num/8 + 8
	if len(o) <= i {
		return
	}
	o[i] = o[i] & (1 << (num % 8))
}

func (o Tracker) ContentSize() uint64 {
	if len(o) < 8 {
		return 0
	}
	return binary.LittleEndian.Uint64(o[:8])
}

func (o Tracker) ChunkSize() uint64 {
	ts := o.ContentSize()
	cs := ts / uint64(len(o)-8) / 8
	if cs*uint64(len(o)-8)*8 < ts {
		cs++
	}
	return cs
}

func (o Tracker) OffsetRange(num int) (uint64, uint64) {
	if num >= (len(o)-8)*8 {
		cs := o.ContentSize()
		return cs, cs
	}

	start := uint64(num) * o.ChunkSize()
	stop := start + o.ChunkSize() - 1

	return start, stop
}

func (o Tracker) ProcessedPart() int {
	i := 0
	for _, b := range o[8:] {
		i += bits.OnesCount8(b)
	}
	return i
}

func (o Tracker) ProcessedBytes() uint64 {
	pb := uint64(o.ProcessedPart()) * o.ChunkSize()
	return min(pb, o.ContentSize())
}

func (o Tracker) MarshalYAML() ([]byte, error) {
	return []byte(base64.StdEncoding.EncodeToString(o)), nil
}

func (o *Tracker) UnmarshalYAML(bb []byte) error {
	b, err := base64.StdEncoding.DecodeString(string(bb))
	*o = b
	return err
}

package bools

import (
	"encoding/hex"
	"errors"
	"sync"
)

// Bools represent a number of booleans. A fancy []bool
type Bools []byte

func (o Bools) Length() int {
	if len(o) < 2 {
		return 0
	}
	return (len(o)-1)*8 - int(o[0])
}

func (o Bools) IsOn(num int) bool {
	i := num/8 + 1
	if len(o) <= i {
		return false
	}
	return o[i]>>(num%8)&1 > 0
}

func (o Bools) On(num int) {
	i := num/8 + 1
	if len(o) <= i {
		return
	}
	o[i] = o[i] | 1<<(num%8)
}

func (o Bools) Off(num int) {
	i := num/8 + 1
	if len(o) <= i {
		return
	}
	o[i] = o[i] & (1<<(num%8))
}

type Booleans struct {
	data []byte
	lock sync.RWMutex
}

func (b *Booleans) Set(num int) {
	index := num / 8
	byteIndex := byte(num - (index * 8))
	b.lock.Lock()
	defer b.lock.Unlock()
	b.data[index] = b.data[index] | (1 << byteIndex)
}

func (b *Booleans) Unset(num int) {
	index := num / 8
	byteIndex := byte(num - (index * 8))
	b.lock.Lock()
	defer b.lock.Unlock()
	b.data[index] = b.data[index] & ^(1 << byteIndex)
}

func (b *Booleans) Get(num int) bool {
	b.lock.RLock()
	defer b.lock.RUnlock()

	index := num / 8
	byteIndex := byte(num - (index * 8))
	return b.data[index]&(1<<byteIndex) > 0
}

func (b *Booleans) Hex() string {
	return hex.EncodeToString(b.data)
}

func (b *Booleans) Length() int {
	return len(b.data)
}

func (b *Booleans) Val(index int) byte {
	return b.data[index]
}

func (b *Booleans) MarshalJSON() ([]byte, error) {
	if len(b.data) == 0 {
		return []byte(`""`), nil
	}
	return []byte(`"` + hex.EncodeToString(b.data) + `"`), nil
}

func (b *Booleans) MarshalYAML() ([]byte, error) {
	return b.MarshalJSON()
}

func (b *Booleans) UnmarshalYAML(bb []byte) error {
	return b.UnmarshalJSON(bb)
}

func (b *Booleans) UnmarshalJSON(bb []byte) error {
	if len(bb) < 2 || bb[0] != bb[len(bb)-1] || bb[0] != '"' {
		return errors.New("unexpected input for Booleans: " + string(bb))
	}

	if len(bb) == 2 {
		return nil
	}

	bx, err := hex.DecodeString(string(bb[1 : len(bb)-1]))
	if err != nil {
		return err
	}
	b.data = bx
	return nil
}

func New(size int) *Booleans {
	length := size / 8
	if length*8 < size {
		length++
	}
	b := make([]byte, length)
	return &Booleans{data: b}
}

func NewFromHex(s string) (*Booleans, error) {
	b, err := hex.DecodeString(s)
	if err != nil {
		return nil, err
	}
	return &Booleans{data: b}, nil
}

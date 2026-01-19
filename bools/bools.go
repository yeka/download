package bools

// Bools represent a number of booleans. A fancy []bool
// First byte represent the number of unused bits at the last byte
type Bools []byte

func NewBools(size int) Bools {
	l := size / 8
	r := (8 - (size - (l * 8))) % 8
	if r > 0 {
		l++
	}
	b := make(Bools, l+1)
	b[0] = byte(r)
	return b
}

func (o Bools) Length() int {
	if len(o) < 2 {
		return 0
	}
	return (len(o)-1)*8 - int(o[0])
}

func (o Bools) IsSet(num int) bool {
	i := num/8 + 1
	if len(o) <= i {
		return false
	}
	return o[i]>>(num%8)&1 > 0
}

func (o Bools) Set(num int) {
	i := num/8 + 1
	if len(o) <= i {
		return
	}
	o[i] = o[i] | 1<<(num%8)
}

func (o Bools) Unset(num int) {
	i := num/8 + 1
	if len(o) <= i {
		return
	}
	o[i] = o[i] & (1 << (num % 8))
}

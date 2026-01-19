package internal

// SplitNumberIntoNParts returns an array of n numbers
// eg: (10, 2) -> 0-4, 5-9
func SplitNumberIntoNParts(num uint64, n uint64) [][2]uint64 {
	partSize := num / n
	if n*partSize < num {
		partSize++
	}
	res := make([][2]uint64, n)
	for i := range n {
		res[i] = [2]uint64{i * partSize, (i+1)*partSize - 1}
	}
	if res[n-1][1] >= num {
		res[n-1][1] = num - 1
	}
	return res
}

// SplitNumberWithSize returns an array of numbers
// eg: (10, 4) -> 0-3, 4-7, 8-9
func SplitNumberWithSize(num uint64, size uint64) [][2]uint64 {
	n := num / size
	if n*size < num {
		n++
	}
	res := make([][2]uint64, n)
	for i := range n {
		res[i] = [2]uint64{i * size, (i+1)*size - 1}
	}
	if res[n-1][1] >= num {
		res[n-1][1] = num - 1
	}
	return res
}

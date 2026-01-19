package internal

type Tracker interface {
	TargetPath() string
	ContentSize() uint64
	NumberOfParts() int
	IsPartOK(partNum int) bool
	SetPartAsOK(partNum int)
	SetPartNotOK(partNum int)
}

type TrackerInfo struct {
	File     string
	Size     uint64
	Part     int
	Progress []byte
}

// func NewTracker(targetPath string, size uint64, chunkSize uint64) Tracker {
// 	part := size / chunkSize
// 	if part*chunkSize < size {
// 		part++
// 	}

// 	pb := part / 8
// 	if pb*8 < part {
// 		pb++
// 	}

// 	t := &TrackerInfo{
// 		File:     targetPath,
// 		Size:     size,
// 		Part:     int(part),
// 		Progress: make([]byte, pb),
// 	}
// 	return t
// }

// [remaining-bits, bits...]

/*
Usage:
download -t tracker.yaml -s 5m -c 3 link
-t tracker file to use (default: tracker.yaml)
-s chunk size (default: 5MB)
-c number of concurrent download
-d if link can't be split, download anyway
// if link cannot be downloaded, error
// if link don't support range, don't download
// if tracker-file not found, create one
*/

package tracker

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/yeka/download/bools"
)

type Tracker struct {
	Link string 

	TargetFileName string
	TotalSize      uint64
	TotalPart      uint64
	PartStatus     *bools.Booleans

	OnProgress func(t Tracker) `json:"-" yaml:"-"` // register a function to monitor progress

	DownloadStart  time.Time `json:"-" yaml:"-"`
	ProcessedPart  uint64    `json:"-" yaml:"-"`
	ProcessedBytes uint64    `json:"-" yaml:"-"`

	fileHandler *os.File
	chunkSize   uint64
}

var defaultChunkSize uint64 = 5_000_000

/*
	Download()
	- recheck trackerinfo
	- openFile()
	- SplitWork()
	- close open file
	FetchPart(partNumber int) http.Respnse, error
	- openFile()
	getChunkOffset(partNumber int) (int, int)

*/

func (t *Tracker) Download() error {

	return nil
}

func (t *Tracker) fetchInfo() (LinkInfo, error) {
	res, err := http.Head(t.Link)
	if res.Body != nil {
		res.Body.Close()
	}

	info := LinkInfo{Response: res}
	if err != nil {
		return info, err
	}

	ranges := res.Header.Get("accept-ranges")
	if ranges == "" {
		return info, errors.New("accept-ranges header not found")
	}
	if ranges != "bytes" {
		return info, errors.New("accept-ranges header not supported: " + ranges)
	}
	info.RangeSupport = true

	contentSize, err := strconv.ParseUint(res.Header.Get("content-length"), 10, 64)
	if err != nil {
		return info, errors.New("invalid content-length header")
	}
	info.ContentSize = contentSize

	if t.TotalSize == 0 {
		t.TotalSize = contentSize
	}
	if t.TotalSize != contentSize {
		return info, errors.New("existing size doesn't match")
	}

	chunkSize := defaultChunkSize
	if t.chunkSize > 0 {
		chunkSize = t.chunkSize
	}
	totalPart := (contentSize / chunkSize)
	if totalPart*chunkSize < contentSize {
		totalPart++
	}
	if t.TotalPart == 0 {
		t.TotalPart = totalPart
	}
	if t.TotalPart != totalPart {
		return info, errors.New("existing total part doesn't match")
	}

	if t.PartStatus.Length() == 0 {
		t.PartStatus = bools.New(int(t.TotalPart))
	}

	t.update()
	return info, nil
}

func (t *Tracker) fetchPart(partNumber uint64) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, t.Link, nil)
	if err != nil {
		return nil, err
	}

	startOffset, stopOffset := t.getChunkRange(partNumber)
	req.Header.Set("Range", fmt.Sprintf("bytes=%v-%v", startOffset, stopOffset))

	return http.DefaultClient.Do(req)
}

func (t *Tracker) savePart(partNumber uint64, reader io.ReadCloser) error {
	defer reader.Close()

	startOffset, _ := t.getChunkRange(partNumber)
	w := io.NewOffsetWriter(t.fileHandler, int64(startOffset))
	n, err := io.Copy(w, reader)

	if err == nil {
		t.PartStatus.Set(int(partNumber))
		t.ProcessedBytes += uint64(n)
		t.ProcessedPart += 1
	}

	return err
}

func (t *Tracker) Close() error {
	if t.fileHandler == nil {
		return nil
	}
	return t.fileHandler.Close()
}

func (t *Tracker) openFile() error {
	stat, err := os.Stat(t.TargetFileName)
	if stat != nil && stat.IsDir() {
		return errors.New("target is directory")
	}

	if err != nil && errors.Is(err, os.ErrNotExist) {
		return err
	}

	if errors.Is(err, os.ErrNotExist) {
		f, err := os.Create(t.TargetFileName)
		if err != nil {
			return err
		}
		f.Close()

		err = os.Truncate(t.TargetFileName, int64(t.TotalSize))
		if err != nil {
			return err
		}
	}

	t.fileHandler, err = os.OpenFile(t.TargetFileName, os.O_RDWR, 0666)
	return err
}

func (t Tracker) getChunkRange(partNumber uint64) (uint64, uint64) {
	chunkSize := t.TotalSize / t.TotalPart
	if chunkSize*t.TotalPart < t.TotalSize {
		chunkSize++
	}
	return min(t.TotalSize-1, partNumber*chunkSize), min(t.TotalSize-1, (partNumber*chunkSize)+chunkSize-1)
}

func (t Tracker) update() {
	if t.OnProgress != nil {
		t.OnProgress(t)
	}
}

type LinkInfo struct {
	Response     *http.Response
	ContentSize  uint64
	RangeSupport bool
}

type downloadStatus struct {
	ContentSize uint64
	TotalPart   uint64
	Progress    []byte
}

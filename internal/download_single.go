package internal

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path"
	"strconv"
	"time"
)

type SingleDownload struct {
	Link    string
	File    string
	Tracker Tracker
}

type linkInfo struct {
	Response     *http.Response
	ContentSize  uint64
	RangeSupport bool
}

type ProgressInfo struct {
	DonePart       int
	TotalPart      int
	DoneBytes      uint64
	TotalBytes     uint64
	SpeedPerSecond float64
}

func (sd *SingleDownload) Download(ctx context.Context, options ...Option) error {
	opt := DefaultOpt()
	for _, fn := range options {
		fn(&opt)
	}

	err := sd.initFileName()
	if err != nil {
		return err
	}

	_, err = sd.fetchInfo(uint64(opt.ChunkSize))
	if err != nil {
		return err
	}
	opt.TrackUpdateFn()

	speed := &Speed{Start: time.Now()}
	piCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	go sd.inform(piCtx, opt, speed)

	fh, err := sd.openFile()
	if err != nil {
		return err
	}
	defer fh.Close()

	type Res struct {
		i int
		b io.ReadCloser
	}
	feed, wait := Worker(opt.Concurrent, 1,
		func(i int) (Res, error) {
			start, stop := sd.Tracker.OffsetRange(i)
			res, err := sd.fetchPart(start, stop)
			if err != nil {
				slog.Error(err.Error())
				return Res{}, err
			}

			return Res{i, speed.WrapReadCloser(res.Body)}, err
		},
		func(r Res) {
			err := sd.savePart(fh, r.i, r.b)
			if err != nil {
				slog.Error(err.Error())
			}
			opt.TrackUpdateFn()
		},
	)
	for i := range sd.Tracker.Length() {
		feed(i)
	}
	wait()
	return nil
}

func (sd SingleDownload) getInfo(speed *Speed) ProgressInfo {
	return ProgressInfo{
		DonePart:       sd.Tracker.ProcessedPart(),
		TotalPart:      sd.Tracker.Length(),
		DoneBytes:      speed.BytesRead.Load(),
		TotalBytes:     sd.Tracker.ContentSize(),
		SpeedPerSecond: speed.BytesPerSecond(),
	}
}

func (sd SingleDownload) inform(ctx context.Context, opt opt, speed *Speed) {
	defer func() {
		opt.ProgressInfoFn(sd.getInfo(speed))
	}()

	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(opt.ProgressInfoEvery):
			opt.ProgressInfoFn(sd.getInfo(speed))
		}
	}
}

func (sd *SingleDownload) initFileName() error {
	if sd.File == "" {
		u, err := url.Parse(sd.Link)
		if err != nil {
			return err
		}

		// 	check if file exists, rename to avoid replacing
		sd.File = path.Base(u.Path)
	}
	return nil
}

func (sd *SingleDownload) fetchInfo(chunkSize uint64) (linkInfo, error) {
	res, err := http.Head(sd.Link)
	if res.Body != nil {
		res.Body.Close()
	}

	info := linkInfo{Response: res}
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

	if sd.Tracker.ContentSize() == 0 {
		sd.Tracker = NewTracker(contentSize, chunkSize)
	}
	if sd.Tracker.ContentSize() != contentSize {
		return info, errors.New("existing size doesn't match")
	}

	return info, nil
}

func (sd *SingleDownload) fetchPart(startOffset, stopOffset uint64) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, sd.Link, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%v-%v", startOffset, stopOffset))

	return http.DefaultClient.Do(req)
}

func (sd *SingleDownload) openFile() (*os.File, error) {
	stat, err := os.Stat(sd.File)
	if stat != nil && stat.IsDir() {
		return nil, errors.New("target is directory")
	}

	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	if errors.Is(err, os.ErrNotExist) {
		f, err := os.Create(sd.File)
		if err != nil {
			return nil, err
		}
		f.Close()

		err = os.Truncate(sd.File, int64(sd.Tracker.ContentSize()))
		if err != nil {
			return nil, err
		}
	}

	return os.OpenFile(sd.File, os.O_RDWR, 0666)
}

func (sd *SingleDownload) writeFileAt(file *os.File, offset uint64, reader io.ReadCloser) error {
	defer reader.Close()

	w := io.NewOffsetWriter(file, int64(offset))
	_, err := io.Copy(w, reader)
	return err
}

func (sd *SingleDownload) savePart(file *os.File, partNumber int, reader io.ReadCloser) error {
	start, _ := sd.Tracker.OffsetRange(partNumber)
	err := sd.writeFileAt(file, start, reader)
	if err == nil {
		sd.Tracker.Set(partNumber)
	}

	return err
}

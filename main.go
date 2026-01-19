package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/url"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/goccy/go-yaml"
	"github.com/yeka/download/bools"
	"github.com/yeka/download/internal"
	"github.com/yeka/download/tracker"
	"github.com/yeka/download/web"
)

type Manager struct {
	TrackerFile string
	Client      *web.HTTPClient
	Concurrent  int
	trackers    []tracker.Tracker
	lock        sync.Mutex
}

/*
TODO Usage:
download -t tracker.yaml -s 5m -c 3 link
-t tracker file to use (default: tracker.yaml)
-s chunk size (default: 5MB)
-c number of concurrent download
-d if link can't be split, download anyway
// if link cannot be downloaded, error
// if link don't support range, don't download
// if tracker-file not found, create one
*/

func main() {
	yamlFile := "tracker.yaml"
	md := []*internal.SingleDownload{}
	err := internal.LoadYaml(yamlFile, &md)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Error("load yaml: " + err.Error())
		os.Exit(1)
	}

	opts := []internal.Option{
		internal.WithConcurrentWorker(4),
		internal.WithChunkSize(5_000_000),
		internal.WithTrackUpdateFunction(func() {
			err = internal.SaveYaml(yamlFile, md)
			if err != nil {
				slog.Error("save yaml: " + err.Error())
			}
		}),
		internal.WithProgressInfoFunction(func(pi internal.ProgressInfo) {
			s := "bps"
			speed := pi.SpeedPerSecond
			eta := time.Duration(0)
			if speed > 0 {
				eta = time.Duration(uint64(float64(pi.TotalBytes-pi.DoneBytes)/speed) * uint64(time.Second))
			}
			if speed >= 1000 {
				s = "kbps"
				speed /= 1000
			}
			if speed >= 1000 {
				s = "mbps"
				speed /= 1000
			}

			speedStr := fmt.Sprintf("%.2f", speed)
			speedStr = strings.TrimRight(speedStr, "0")
			speedStr = strings.TrimRight(speedStr, ".")

			percentage := pi.DoneBytes * 100 / pi.TotalBytes
			fmt.Printf("\r%d/%d (%d%%), %v%v ETA: %v  ", pi.DonePart, pi.TotalPart, percentage, speedStr, s, eta.String())
		}, 0),
	}

	for _, sd := range md {
		slog.Info("downloading", "link", sd.Link)
		err = sd.Download(context.Background(), opts...)
		if err != nil {
			slog.Error(err.Error())
			continue
		}
	}
}

func main1() {
	m := Manager{TrackerFile: "tracker.yaml", Client: web.New(), Concurrent: 4}
	err := m.LoadTrackers()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(m.Download())

	fmt.Println("Done")
}

func (m *Manager) LoadTrackers() error {
	f, err := os.Open(m.TrackerFile)
	if err != nil {
		fresh := false
		if pErr := (*os.PathError)(nil); errors.As(err, &pErr) {
			m.trackers = make([]tracker.Tracker, 0)
			err = m.SaveTracker()
			fresh = true
		}
		if err != nil {
			return err
		}
		if fresh {
			return nil
		}
	}
	defer f.Close()

	return yaml.NewDecoder(f).Decode(&m.trackers)
}

func (m *Manager) SaveTracker() error {
	m.lock.Lock()
	defer m.lock.Unlock()

	f, err := os.Create(m.TrackerFile)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := yaml.NewEncoder(f,
		yaml.IndentSequence(true),
		yaml.UseLiteralStyleIfMultiline(true),
	)
	return enc.Encode(m.trackers)
}

func (m *Manager) Download() error {
	for i := range m.trackers {
		err := m.downloadFile(&m.trackers[i])
		if err != nil {
			return err
		}
	}
	return nil
}

func (m *Manager) downloadFile(t *tracker.Tracker) error {
	if t.TargetFileName == "" {
		u, err := url.Parse(t.Link)
		if err != nil {
			return err
		}

		// 	check if file exists, rename to avoid replacing
		t.TargetFileName = path.Base(u.Path)
	}

	// TODO how to not run this everytime
	if err := m.downloadPreCheck(t); err != nil {
		return err
	}

	processed := atomic.Uint64{}
	start := time.Now()
	processedBytes := atomic.Uint64{}

	// internal.Worker(m.Concurrent, m.downloadPart, 1, m.handleDownloadedPart)

	jobs := make([]Request, 0)
	parts := SplitNumberIntoNParts(t.TotalSize, t.TotalPart)
	for i, v := range parts {
		if t.PartStatus.Get(i) {
			processed.Add(1)
			continue
		}

		job := Request{
			Tracker: t,
			Part:    i,
			Start:   v[0],
			End:     v[1],
		}
		jobs = append(jobs, job)
	}

	internal.StartWorker(m.Concurrent, jobs, func(r Request) Response {
		_, b, err := m.Client.Get(t.Link, r.Start, r.End)
		if err != nil {
			slog.Error(err.Error())
		}

		err = m.savePart(t.TargetFileName, int64(r.Start), b)
		if err != nil {
			slog.Error(err.Error())
		}

		processed.Add(1)
		processedBytes.Add(uint64(len(b)))
		speedInfo(processed.Load(), t.TotalPart, processedBytes.Load(), t.TotalSize, time.Since(start))
		// speed := processedBytes.Load() / uint64(time.Since(start).Seconds()) / 1000000
		// fmt.Print("\r", processed.Load(), "/", t.NPart, " - ", speed, "MB/s")

		t.PartStatus.Set(r.Part)
		err = m.SaveTracker()
		if err != nil {
			slog.Error(err.Error())
		}

		return Response{Request: r}
	}, func(r Response) {
	})

	return nil
}

func (m *Manager) downloadPart(req Request) (Response, error) {
	_, b, err := m.Client.Get(req.Tracker.Link, req.Start, req.End)
	return Response{Request: req, Bytes: b}, err
}

func (m *Manager) handleDownloadedPart(res Response) {
	err := m.savePart(res.Tracker.TargetFileName, int64(res.Start), res.Bytes)
	if err != nil {
		slog.Error(err.Error())
	}

	res.Tracker.ProcessedPart++
	res.Tracker.ProcessedBytes += uint64(len(res.Bytes))
	speedInfo2(*res.Tracker)

	res.Tracker.PartStatus.Set(res.Part)
	err = m.SaveTracker()
	if err != nil {
		slog.Error(err.Error())
	}
}

func (m *Manager) downloadPreCheck(t *tracker.Tracker) error {
	fmt.Println("Checking:", t.Link)
	header, err := m.Client.Head(t.Link)
	if err != nil {
		return err
	}

	length, _ := strconv.ParseUint(header.Get("content-length"), 10, 64)
	ranges := header.Get("accept-ranges")
	if ranges != "bytes" {
		return errors.New("Range not supported")
	}

	if t.TotalSize == 0 {
		chunkSize := uint64(5_000_000)
		t.TotalSize = length
		t.TotalPart = (length / chunkSize)
		if t.TotalPart*chunkSize < length {
			t.TotalPart++
		}
		t.PartStatus = bools.New(int(t.TotalPart))

		// Init file
		if err := m.initFile(t.TargetFileName, int64(length)); err != nil {
			return err
		}
	}
	if t.TotalSize != length {
		return errors.New("size didn't match")
	}

	return m.SaveTracker()
}

func (m *Manager) initFile(filename string, size int64) error {
	slog.Info("creating file: " + filename)
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	f.Close()

	err = os.Truncate(filename, size)
	return err
}

func (m *Manager) savePart(filename string, offset int64, data []byte) error {
	m.lock.Lock()
	defer m.lock.Unlock()

	file, err := os.OpenFile(filename, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteAt(data, offset)
	return err
}

type Request struct {
	Tracker *tracker.Tracker
	Part    int
	Start   uint64
	End     uint64
}

type Response struct {
	Request
	Bytes []byte
}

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

func speedInfo(i, n, pb, tb uint64, d time.Duration) {
	s := "bps"
	speed := float64(pb) / d.Seconds()
	eta := time.Duration(0)
	if speed > 0 {
		eta = time.Duration(uint64(float64(tb-pb)/speed) * uint64(time.Second))
	}
	if speed >= 1000 {
		s = "kbps"
		speed /= 1000
	}
	if speed >= 1000 {
		s = "mbps"
		speed /= 1000
	}

	speedStr := fmt.Sprintf("%.2f", speed)
	speedStr = strings.TrimRight(speedStr, "0")
	speedStr = strings.TrimRight(speedStr, ".")

	percentage := i * 100 / n
	fmt.Printf("\r%d%%, %d/%d, %v %v ETA: %v  ", percentage, i, n, speedStr, s, eta.String())
}

func speedInfo2(t tracker.Tracker) {
	s := "bps"
	speed := float64(t.ProcessedBytes) / time.Since(t.DownloadStart).Seconds()
	eta := time.Duration(0)
	if speed > 0 {
		eta = time.Duration(uint64(float64(t.TotalSize-t.ProcessedBytes)/speed) * uint64(time.Second))
	}
	if speed >= 1000 {
		s = "kbps"
		speed /= 1000
	}
	if speed >= 1000 {
		s = "mbps"
		speed /= 1000
	}

	speedStr := fmt.Sprintf("%.2f", speed)
	speedStr = strings.TrimRight(speedStr, "0")
	speedStr = strings.TrimRight(speedStr, ".")

	percentage := t.ProcessedPart * 100 / t.TotalPart
	fmt.Printf("\r%d%%, %d/%d, %v %v ETA: %v  ", percentage, t.ProcessedPart, t.TotalPart, speedStr, s, eta.String())
}

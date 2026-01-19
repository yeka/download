package internal

import (
	"io"
	"sync/atomic"
	"time"
)

type Speed struct {
	Start     time.Time
	BytesRead atomic.Uint64
}

func (s *Speed) WrapReadCloser(b io.ReadCloser) io.ReadCloser {
	return &SpeedReadCloser{speed: s, ReadCloser: b}
}

func (s *Speed) BytesPerSecond() float64 {
	seconds := time.Since(s.Start).Seconds()
	if seconds == 0 {
		return 0
	}
	return float64(s.BytesRead.Load()) / seconds
}

type SpeedReadCloser struct {
	io.ReadCloser
	speed *Speed
}

func (rc SpeedReadCloser) Read(b []byte) (int, error) {
	n, err := rc.ReadCloser.Read(b)
	rc.speed.BytesRead.Add(uint64(n))
	return n, err
}

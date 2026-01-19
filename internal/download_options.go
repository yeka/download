package internal

import "time"

type opt struct {
	Concurrent        int
	ChunkSize         int
	TrackUpdateFn     func()
	ProgressInfoFn    func(pi ProgressInfo)
	ProgressInfoEvery time.Duration
}

func DefaultOpt() opt {
	return opt{
		Concurrent:        5,
		ChunkSize:         5_000_000,
		TrackUpdateFn:     func() {},
		ProgressInfoFn:    func(pi ProgressInfo) {},
		ProgressInfoEvery: 2 * time.Second,
	}
}

type Option func(*opt)

func WithConcurrentWorker(n int) Option {
	return func(o *opt) {
		if n >= 1 {
			o.Concurrent = n
		}
	}
}

func WithChunkSize(n int) Option {
	return func(o *opt) {
		if n >= 1 {
			o.ChunkSize = n
		}
	}
}

func WithTrackUpdateFunction(fn func()) Option {
	return func(o *opt) {
		if fn != nil {
			o.TrackUpdateFn = fn
		}
	}
}

func WithProgressInfoFunction(fn func(ProgressInfo), every time.Duration) Option {
	return func(o *opt) {
		if every >= time.Second {
			o.ProgressInfoEvery = every
		}

		if fn != nil {
			o.ProgressInfoFn = fn
		}
	}
}

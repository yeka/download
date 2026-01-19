package internal

import (
	"sync"
)

// TODO no need for result handler
// TODO require context for graceful stop

type WorkFn[T, U any] func(T) U
type HandleFn[U any] func(U)

func StartWorker[T, U any](numberOfWorker int, works []T, workFn WorkFn[T, U], handleFn HandleFn[U]) {
	work := make(chan T)
	res := make(chan U)
	done := make(chan bool)

	wg := sync.WaitGroup{}
	// prepare worker
	for range numberOfWorker {
		wg.Go(func() {
			// slog.Info("worker #" + strconv.Itoa(i) + " started")
			for w := range work {
				v := workFn(w)
				res <- v
			}
		})
	}

	// spread works
	go func() {
		for _, s := range works {
			work <- s
		}
		close(work)
	}()

	// handle result concurrently
	go func() {
		for s := range res {
			handleFn(s)
		}
		done <- true
	}()

	wg.Wait()
	close(res)
	<-done
	close(done)
}

func Worker[J, R any](numJobWorker int, jobHandler func(J) (R, error), numResultWorker int, resultHandler func(R)) (feed func(J), wait func()) {
	jobs := make(chan J)
	feed = func(job J) {
		jobs <- job
	}
	results := make(chan R)

	// spwan worker
	wg := sync.WaitGroup{}
	for range numJobWorker {
		wg.Go(func() {
			// slog.Info("worker #" + strconv.Itoa(i) + " started")
			for j := range jobs {
				res, err := jobHandler(j)
				if err != nil {
					continue
				}
				results <- res
			}
		})
	}

	// spwan handler
	wgres := sync.WaitGroup{}
	for range numResultWorker {
		wgres.Go(func() {
			for res := range results {
				resultHandler(res)
			}
		})
	}

	wait = func() {
		close(jobs)
		wg.Wait()
		close(results)
		wgres.Wait()
	}
	return
}

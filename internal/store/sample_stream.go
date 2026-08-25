package store

import "errors"

var ErrInvalidStreamSample = errors.New("invalid stream sample")

func ProduceSampleStream(values []int) (<-chan int, <-chan error) {
	out := make(chan int)
	errs := make(chan error)
	go func() {
		for _, value := range values {
			if value < 0 {
				errs <- ErrInvalidStreamSample
				return
			}
			out <- value
		}
		close(out)
		close(errs)
	}()
	return out, errs
}

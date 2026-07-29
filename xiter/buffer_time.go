package xiter

import (
	"iter"
	"time"
)

// BufferTime 按时间窗口收集元素，并按批次输出。
func BufferTime[V any](seq iter.Seq[V], d time.Duration) iter.Seq[[]V] {
	return func(yield func([]V) bool) {
		buffer := make([]V, 0)

		timer := time.NewTimer(d)
		defer timer.Stop()

		done := make(chan struct{})
		values := make(chan V)

		go func() {
			defer close(values)
			for v := range seq {
				values <- v
			}
			close(done)
		}()

		for {
			select {
			case val, ok := <-values:
				if !ok {
					if len(buffer) > 0 {
						if !yield(buffer) {
							return
						}
					}
					return
				}
				buffer = append(buffer, val)
				timer.Reset(d)
			case <-timer.C:

				if len(buffer) > 0 {
					if !yield(buffer) {
						return
					}

					buffer = make([]V, 0)
				}

				timer.Reset(d)

			case <-done:
				select {
				case <-timer.C:
					if len(buffer) > 0 {
						if !yield(buffer) {
							return
						}
					}
				default:
					if len(buffer) > 0 {
						if !yield(buffer) {
							return
						}
					}
				}
				return
			}
		}
	}
}

// BufferTime2 按时间窗口收集键值对，并按批次输出 Pair 切片。
func BufferTime2[K, V any](seq iter.Seq2[K, V], d time.Duration) iter.Seq[[]Pair[K, V]] {
	return func(yield func([]Pair[K, V]) bool) {
		buffer := make([]Pair[K, V], 0)

		timer := time.NewTimer(d)
		defer timer.Stop()

		type pair struct {
			K K
			V V
		}
		done := make(chan struct{})
		values := make(chan pair)

		go func() {
			defer close(values)
			for k, v := range seq {
				values <- pair{K: k, V: v}
			}
			close(done)
		}()

		for {
			select {
			case val, ok := <-values:
				if !ok {
					if len(buffer) > 0 {
						if !yield(buffer) {
							return
						}
					}
					return
				}
				buffer = append(buffer, Pair[K, V]{K: val.K, V: val.V})
				timer.Reset(d)
			case <-timer.C:
				if len(buffer) > 0 {
					if !yield(buffer) {
						return
					}
					buffer = make([]Pair[K, V], 0)
				}
				timer.Reset(d)
			case <-done:
				select {
				case <-timer.C:
					if len(buffer) > 0 {
						if !yield(buffer) {
							return
						}
					}
				default:
					if len(buffer) > 0 {
						if !yield(buffer) {
							return
						}
					}
				}
				return
			}
		}
	}
}

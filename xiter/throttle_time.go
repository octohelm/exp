package xiter

import (
	"iter"
	"time"
)

// ThrottleTime 在时间窗口内最多输出一个元素。
func ThrottleTime[V any](seq iter.Seq[V], d time.Duration) iter.Seq[V] {
	return func(yield func(V) bool) {
		timer := time.NewTimer(d)
		defer timer.Stop()

		canEmit := true

		values := make(chan V)
		done := make(chan struct{})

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
					timer.Stop()
					return
				}
				if canEmit {
					if !yield(val) {
						return
					}
					canEmit = false
					timer.Reset(d)
				}
			case <-timer.C:
				canEmit = true
				timer.Reset(d)
			case <-done:
				return
			}
		}
	}
}

// ThrottleTime2 在时间窗口内最多输出一个键值对。
func ThrottleTime2[K, V any](seq iter.Seq2[K, V], d time.Duration) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		timer := time.NewTimer(d)
		defer timer.Stop()

		canEmit := true

		type pair struct {
			K K
			V V
		}
		values := make(chan pair)
		done := make(chan struct{})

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
					timer.Stop()
					return
				}
				if canEmit {
					if !yield(val.K, val.V) {
						return
					}
					canEmit = false
					timer.Reset(d)
				}
			case <-timer.C:
				canEmit = true
				timer.Reset(d)
			case <-done:
				return
			}
		}
	}
}

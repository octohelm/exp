package xiter

import (
	"iter"
	"time"
)

// DebounceTime 在每个时间窗口内只输出最后一个元素。
func DebounceTime[V any](seq iter.Seq[V], d time.Duration) iter.Seq[V] {
	return func(yield func(V) bool) {
		bufferedSeq := BufferTime(seq, d)

		for buffer := range bufferedSeq {
			if len(buffer) > 0 {
				lastValue := buffer[len(buffer)-1]
				if !yield(lastValue) {
					return
				}
			}
		}
	}
}

// DebounceTime2 在每个时间窗口内只输出最后一个键值对。
func DebounceTime2[K, V any](seq iter.Seq2[K, V], d time.Duration) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		bufferedSeq := BufferTime2(seq, d)

		for buffer := range bufferedSeq {
			if len(buffer) > 0 {
				last := buffer[len(buffer)-1]
				if !yield(last.K, last.V) {
					return
				}
			}
		}
	}
}

package xiter

import (
	"iter"
)

// Skip 跳过前 n 个元素。
func Skip[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		seq(func(v T) bool {
			if n > 0 {
				n--
				return true
			}
			return yield(v)
		})
	}
}

// Skip2 跳过前 n 个键值对。
func Skip2[K, V any](seq iter.Seq2[K, V], n int) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		seq(func(k K, v V) bool {
			if n > 0 {
				n--
				return true
			}
			return yield(k, v)
		})
	}
}

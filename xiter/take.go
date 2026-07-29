package xiter

import (
	"iter"
)

// Take 只保留前 n 个元素。
func Take[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return
		}

		seq(func(v T) bool {
			if !yield(v) {
				return false
			}
			n--
			return n > 0
		})
	}
}

// Take2 只保留前 n 个键值对。
func Take2[K, V any](seq iter.Seq2[K, V], n int) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		if n <= 0 {
			return
		}
		seq(func(k K, v V) bool {
			if !yield(k, v) {
				return false
			}
			n--
			return n > 0
		})
	}
}

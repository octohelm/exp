package xiter

import (
	"iter"
)

// Flatten 展平由多个子序列组成的序列。
func Flatten[T any](seq iter.Seq[iter.Seq[T]]) iter.Seq[T] {
	return func(yield func(T) bool) {
		seq(func(s iter.Seq[T]) bool {
			cont := true
			s(func(v T) bool {
				cont = yield(v)
				return cont
			})
			return cont
		})
	}
}

// Flatten2 展平由多个 Seq2 子序列组成的序列。
func Flatten2[K, V any](seq iter.Seq[iter.Seq2[K, V]]) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		seq(func(s iter.Seq2[K, V]) bool {
			cont := true
			s(func(k K, v V) bool {
				cont = yield(k, v)
				return cont
			})
			return cont
		})
	}
}

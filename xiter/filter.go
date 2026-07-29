package xiter

import (
	"iter"
)

// Filter 保留满足条件的元素。
func Filter[V any](seq iter.Seq[V], filter func(e V) bool) iter.Seq[V] {
	return func(yield func(V) bool) {
		for e := range seq {
			if filter(e) && !yield(e) {
				return
			}
		}
	}
}

// Filter2 保留满足条件的键值对。
func Filter2[K, V any](seq iter.Seq2[K, V], filter func(K, V) bool) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for k, v := range seq {
			if filter(k, v) && !yield(k, v) {
				return
			}
		}
	}
}

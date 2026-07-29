package xiter

import "iter"

// Pair 表示键值对，用于 Seq2 操作。
type Pair[K, V any] struct {
	K K
	V V
}

func ToPair[K, V any](seq iter.Seq2[K, V]) iter.Seq[Pair[K, V]] {
	return func(yield func(Pair[K, V]) bool) {
		for k, v := range seq {
			if !yield(Pair[K, V]{K: k, V: v}) {
				return
			}
		}
	}
}

// OfPair 从 Pair 列表创建一个 iter.Seq2。
func OfPair[K, V any](pairs ...Pair[K, V]) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for _, p := range pairs {
			if !yield(p.K, p.V) {
				return
			}
		}
	}
}

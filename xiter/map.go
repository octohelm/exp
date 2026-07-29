package xiter

import (
	"iter"
)

// Map 将序列中的每个元素映射为新的值。
func Map[I any, O any](seq iter.Seq[I], m func(e I) O) iter.Seq[O] {
	return func(yield func(O) bool) {
		for e := range seq {
			if !yield(m(e)) {
				return
			}
		}
	}
}

// Map2 将序列中的每个键值对映射为新的键值对。
func Map2[K, V, KO, VO any](seq iter.Seq2[K, V], m func(K, V) (KO, VO)) iter.Seq2[KO, VO] {
	return func(yield func(KO, VO) bool) {
		for k, v := range seq {
			if !yield(m(k, v)) {
				return
			}
		}
	}
}

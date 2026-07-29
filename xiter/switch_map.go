package xiter

import (
	"iter"
)

// SwitchMap 将每个元素映射为一个子序列，并按顺序展开输出。
func SwitchMap[I any, O any](seq iter.Seq[I], m func(e I) iter.Seq[O]) iter.Seq[O] {
	return func(yield func(O) bool) {
		for v := range seq {
			for vv := range m(v) {
				if !yield(vv) {
					return
				}
			}
		}
	}
}

// SwitchMap2 将每个键值对映射为一个 Seq2 子序列，并按顺序展开输出。
func SwitchMap2[K, V, KO, VO any](seq iter.Seq2[K, V], m func(K, V) iter.Seq2[KO, VO]) iter.Seq2[KO, VO] {
	return func(yield func(KO, VO) bool) {
		for k, v := range seq {
			for ko, vo := range m(k, v) {
				if !yield(ko, vo) {
					return
				}
			}
		}
	}
}

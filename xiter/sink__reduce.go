package xiter

import (
	"iter"
)

// Reduce 从初始值开始累计序列中的元素。
func Reduce[R any, T any](seq iter.Seq[T], initial R, reducer func(r R, i T) R) R {
	ret := initial
	seq(func(v T) bool {
		ret = reducer(ret, v)
		return true
	})
	return ret
}

// Reduce2 从初始值开始累计 Seq2 序列中的元素。
func Reduce2[R any, K, V any](seq iter.Seq2[K, V], initial R, reducer func(r R, k K, v V) R) R {
	ret := initial
	seq(func(k K, v V) bool {
		ret = reducer(ret, k, v)
		return true
	})
	return ret
}

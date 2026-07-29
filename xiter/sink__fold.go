package xiter

import (
	"iter"
)

// Fold 使用 reducer 把序列折叠为单个值，从 R 的零值开始累积。
func Fold[R any, T any](seq iter.Seq[T], reducer func(R, T) R) R {
	var prev R
	seq(func(v T) bool {
		prev = reducer(prev, v)
		return true
	})
	return prev
}

// Fold2 使用 reducer 把 Seq2 序列折叠为单个值，从 R 的零值开始累积。
func Fold2[R any, K, V any](seq iter.Seq2[K, V], reducer func(R, K, V) R) R {
	var prev R
	seq(func(k K, v V) bool {
		prev = reducer(prev, k, v)
		return true
	})
	return prev
}

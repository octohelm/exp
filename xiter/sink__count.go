package xiter

import (
	"iter"
)

// Count 统计序列中的元素数量。
func Count[T any](seq iter.Seq[T]) int {
	i := 0
	for range seq {
		i++
	}
	return i
}

// Count2 统计 Seq2 序列中的键值对数量。
func Count2[K, V any](seq iter.Seq2[K, V]) int {
	i := 0
	for range seq {
		i++
	}
	return i
}

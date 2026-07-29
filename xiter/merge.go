package xiter

import (
	"iter"
	"sync"
)

// Merge 并发消费多个序列，并按到达顺序合并输出。
func Merge[T any](seqs ...iter.Seq[T]) iter.Seq[T] {
	if len(seqs) == 0 {
		return func(yield func(T) bool) {
		}
	}

	if len(seqs) == 1 {
		return seqs[0]
	}

	return func(yield func(T) bool) {
		chValue := make(chan T)
		chDone := make(chan struct{})

		wg := &sync.WaitGroup{}

		for _, seq := range seqs {
			wg.Go(func() {
				for v := range seq {
					chValue <- v
				}
			})
		}

		go func() {
			wg.Wait()
			close(chDone)
		}()

		for {
			select {
			case <-chDone:
				return
			case v := <-chValue:
				if !yield(v) {
					return
				}

			}
		}
	}
}

// Merge2 并发消费多个 Seq2 序列，并按到达顺序合并输出。
func Merge2[K, V any](seqs ...iter.Seq2[K, V]) iter.Seq2[K, V] {
	if len(seqs) == 0 {
		return func(yield func(K, V) bool) {
		}
	}

	if len(seqs) == 1 {
		return seqs[0]
	}

	return func(yield func(K, V) bool) {
		type pair struct {
			K K
			V V
		}
		chValue := make(chan pair)
		chDone := make(chan struct{})

		wg := &sync.WaitGroup{}

		for _, seq := range seqs {
			wg.Add(1)
			go func(seq iter.Seq2[K, V]) {
				defer wg.Done()
				for k, v := range seq {
					chValue <- pair{K: k, V: v}
				}
			}(seq)
		}

		go func() {
			wg.Wait()
			close(chDone)
		}()

		for {
			select {
			case <-chDone:
				return
			case p := <-chValue:
				if !yield(p.K, p.V) {
					return
				}
			}
		}
	}
}

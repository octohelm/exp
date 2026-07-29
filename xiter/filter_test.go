package xiter_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/octohelm/x/cmp"
	. "github.com/octohelm/x/testing/v2"

	"github.com/octohelm/exp/xiter"
)

func TestFilter(t *testing.T) {
	t.Run("过滤偶数", func(t *testing.T) {
		src := xiter.Seq(func(yield func(int) bool) {
			for i := range 10 {
				if !yield(i) {
					return
				}
			}
		})

		filteredSeq := xiter.Filter(src, func(x int) bool {
			return x%2 == 0
		})

		Then(t, "结果集应只包含偶数且顺序正确",
			Expect(slices.Collect(filteredSeq), Equal([]int{0, 2, 4, 6, 8})),
			Expect(filteredSeq, Be(cmp.Every(func(v int) error {
				if v%2 != 0 {
					return fmt.Errorf("期望偶数，实际得到 %d", v)
				}
				return nil
			}))),
		)
	})

	t.Run("边界测试", func(t *testing.T) {
		t.Run("全过滤", func(t *testing.T) {
			src := xiter.Of(1, 3, 5)
			filtered := xiter.Filter(src, func(x int) bool { return x%2 == 0 })

			Then(t, "不匹配时应返回空切片",
				Expect(slices.Collect(filtered), Be(cmp.Len[[]int](0))),
			)
		})

		t.Run("空输入", func(t *testing.T) {
			src := xiter.Of[int]()
			filtered := xiter.Filter(src, func(x int) bool { return true })

			Then(t, "空迭代器过滤后仍为空",
				Expect(slices.Collect(filtered), Be(cmp.Nil[[]int]())),
			)
		})
	})
}

func TestFilter2(t *testing.T) {
	t.Run("过滤键为偶数的键值对", func(t *testing.T) {
		src := xiter.OfPair(
			xiter.Pair[int, string]{K: 0, V: "a"},
			xiter.Pair[int, string]{K: 1, V: "b"},
			xiter.Pair[int, string]{K: 2, V: "c"},
		)

		filteredSeq := xiter.Filter2(src, func(k int, v string) bool {
			return k%2 == 0
		})

		m := make(map[int]string)
		for k, v := range filteredSeq {
			m[k] = v
		}

		Then(t, "结果集应只包含键为偶数的键值对",
			Expect(m, Equal(map[int]string{0: "a", 2: "c"})),
		)
	})

	t.Run("全过滤", func(t *testing.T) {
		src := xiter.OfPair(xiter.Pair[int, string]{K: 1, V: "a"})
		filtered := xiter.Filter2(src, func(k int, v string) bool { return false })

		count := 0
		for range filtered {
			count++
		}

		Then(t, "不匹配时应不产生元素",
			Expect(count, Equal(0)),
		)
	})

	t.Run("空输入", func(t *testing.T) {
		src := xiter.OfPair[int, string]()
		filtered := xiter.Filter2(src, func(k int, v string) bool { return true })

		count := 0
		for range filtered {
			count++
		}

		Then(t, "空 Seq2 过滤后仍为空",
			Expect(count, Equal(0)),
		)
	})
}

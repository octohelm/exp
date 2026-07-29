package xiter_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/octohelm/x/cmp"
	. "github.com/octohelm/x/testing/v2"

	"github.com/octohelm/exp/xiter"
)

func TestSkip(t *testing.T) {
	src := xiter.Seq(func(yield func(int) bool) {
		for i := range 3 {
			if !yield(i) {
				return
			}
		}
	})

	t.Run("基础跳过逻辑", func(t *testing.T) {
		values := xiter.Skip(src, 1) // 预期 [1, 2]

		Then(t, "应跳过第一个元素",
			Expect(slices.Collect(values), Equal([]int{1, 2})),
		)
	})

	t.Run("跳过后路径校验", func(t *testing.T) {
		skipped := xiter.Skip(src, 1)

		err := cmp.Every(cmp.Lt(2))(skipped)
		if err != nil {
			e, _ := errors.AsType[*cmp.ErrCheck](err)
			Then(t, "报错路径应基于 Skip 后的新序列索引",
				Expect(string(e.Pointer), Be(cmp.Eq("/1"))),
			)
		}
	})

	t.Run("跳过超过长度的情况", func(t *testing.T) {
		values := xiter.Skip(src, 10)

		Then(t, "结果应为空序列",
			Expect(slices.Collect(values), Be(cmp.Len[[]int](0))),
		)
	})
}

func TestSkip2(t *testing.T) {
	src := xiter.OfPair(
		xiter.Pair[int, string]{K: 0, V: "a"},
		xiter.Pair[int, string]{K: 1, V: "b"},
		xiter.Pair[int, string]{K: 2, V: "c"},
	)

	t.Run("基础跳过逻辑", func(t *testing.T) {
		values := xiter.Skip2(src, 1)

		var keys []int
		for k := range values {
			keys = append(keys, k)
		}

		Then(t, "应跳过第一个元素",
			Expect(keys, Equal([]int{1, 2})),
		)
	})

	t.Run("跳过超过长度", func(t *testing.T) {
		values := xiter.Skip2(src, 10)

		count := 0
		for range values {
			count++
		}

		Then(t, "结果应为空序列",
			Expect(count, Equal(0)),
		)
	})
}

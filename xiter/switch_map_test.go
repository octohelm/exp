package xiter_test

import (
	"errors"
	"iter"
	"slices"
	"testing"

	"github.com/octohelm/x/cmp"
	. "github.com/octohelm/x/testing/v2"

	"github.com/octohelm/exp/xiter"
)

func TestSwitchMap(t *testing.T) {
	src := xiter.Of(0, 1, 2, 3, 4)

	mapped := xiter.SwitchMap(src, func(x int) iter.Seq[int] {
		if x%2 == 0 {
			return xiter.Of(x * 2)
		}
		return xiter.Of(x * x)
	})

	t.Run("基础映射逻辑校验", func(t *testing.T) {
		values := slices.Collect(mapped)
		Then(t, "转换后的值应符合条件分支逻辑",
			Expect(values, Equal([]int{0, 1, 4, 9, 8})),
		)
	})

	t.Run("展平后的错误定位", func(t *testing.T) {
		err := cmp.Every(cmp.Lt(9))(mapped)
		if err != nil {
			e, _ := errors.AsType[*cmp.ErrCheck](err)

			Then(t, "报错路径应指向展平后序列的全局索引 /3",
				Expect(string(e.Pointer), Be(cmp.Eq("/3"))),
			)
		}
	})

	t.Run("1 对多映射测试", func(t *testing.T) {
		multiMapped := xiter.SwitchMap(xiter.Of(1, 2), func(x int) iter.Seq[int] {
			return xiter.Of(x, x+10)
		})

		err := cmp.Every(cmp.Lt(10))(multiMapped)
		if err != nil {
			e, _ := errors.AsType[*cmp.ErrCheck](err)
			Then(t, "1 对多映射时的全局索引应正确",
				Expect(string(e.Pointer), Be(cmp.Eq("/1"))),
			)
		}
	})
}

func TestSwitchMap2(t *testing.T) {
	src := xiter.OfPair(
		xiter.Pair[int, string]{K: 0, V: "a"},
		xiter.Pair[int, string]{K: 1, V: "b"},
	)

	mapped := xiter.SwitchMap2(src, func(k int, v string) iter.Seq2[string, string] {
		if k%2 == 0 {
			return xiter.OfPair(xiter.Pair[string, string]{K: v, V: "even"})
		}
		return xiter.OfPair(xiter.Pair[string, string]{K: v, V: "odd"})
	})

	m := make(map[string]string)
	for k, v := range mapped {
		m[k] = v
	}

	Then(t, "转换后的键值应符合条件分支逻辑",
		Expect(m, Equal(map[string]string{"a": "even", "b": "odd"})),
	)
}

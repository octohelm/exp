package xiter_test

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/octohelm/x/cmp"
	. "github.com/octohelm/x/testing/v2"

	"github.com/octohelm/exp/xiter"
)

func TestMap2(t *testing.T) {
	src := xiter.OfPair(
		xiter.Pair[int, int]{K: 0, V: 0},
		xiter.Pair[int, int]{K: 1, V: 1},
		xiter.Pair[int, int]{K: 2, V: 2},
	)

	t.Run("基础键值对转换", func(t *testing.T) {
		mappedSeq := xiter.Map2(src, func(k, v int) (int, int) {
			return k, v * v
		})

		m := make(map[int]int)
		for k, v := range mappedSeq {
			m[k] = v
		}

		Then(t, "值应为平方值",
			Expect(m, Equal(map[int]int{0: 0, 1: 1, 2: 4})),
		)
	})

	t.Run("类型转换", func(t *testing.T) {
		stringSeq := xiter.Map2(src, func(k, v int) (string, string) {
			return strconv.Itoa(k), "val_" + strconv.Itoa(v)
		})

		m := make(map[string]string)
		for k, v := range stringSeq {
			m[k] = v
		}

		Then(t, "所有键值都应为字符串格式",
			Expect(m, Equal(map[string]string{"0": "val_0", "1": "val_1", "2": "val_2"})),
		)
	})
}

func TestMap(t *testing.T) {
	src := xiter.Seq(func(yield func(int) bool) {
		for i := range 3 {
			if !yield(i) {
				return
			}
		}
	})

	t.Run("基础数值转换", func(t *testing.T) {
		mappedSeq := xiter.Map(src, func(x int) int {
			return x * x
		})

		Then(t, "结果应为平方值",
			Expect(slices.Collect(mappedSeq), Equal([]int{0, 1, 4})),
		)
	})

	t.Run("类型转换与深度断言", func(t *testing.T) {
		stringSeq := xiter.Map(src, func(x int) string {
			return "val_" + strconv.Itoa(x)
		})

		Then(t, "所有转换后的字符串都应符合格式",
			Expect(stringSeq, Be(cmp.Every(func(s string) error {
				if len(s) > 4 && s[:4] == "val_" {
					return nil
				}
				return fmt.Errorf("格式错误")
			}))),
		)
	})
}

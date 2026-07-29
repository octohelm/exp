package xiter

import (
	"errors"
	"slices"
	"testing"

	"github.com/octohelm/x/cmp"
	. "github.com/octohelm/x/testing/v2"
)

func TestFlatten(t *testing.T) {
	src1 := Seq(func(yield func(int) bool) {
		for i := range 3 {
			if !yield(i) {
				return
			}
		}
	})

	src2 := Seq(func(yield func(int) bool) {
		for i := range 3 {
			if !yield(i) {
				return
			}
		}
	})

	flattenedSeq := Flatten(Of(src1, src2))

	t.Run("基本结果校验", func(t *testing.T) {
		Then(t, "扁平化后的结果应符合预期",
			Expect(slices.Collect(flattenedSeq), Equal([]int{
				0, 1, 2,
				0, 1, 2,
			})),
		)
	})

	t.Run("带有 Pointer 路径的元素校验", func(t *testing.T) {
		err := cmp.Every(cmp.Lt(2))(flattenedSeq)
		if err != nil {
			e, _ := errors.AsType[*cmp.ErrCheck](err)

			Then(t, "应精准定位到导致失败的扁平化下标",
				Expect(string(e.Pointer), Be(cmp.Eq("/2"))),
			)
		}
	})
}

func TestFlatten2(t *testing.T) {
	src1 := OfPair(
		Pair[int, string]{K: 0, V: "a"},
		Pair[int, string]{K: 1, V: "b"},
	)
	src2 := OfPair(
		Pair[int, string]{K: 2, V: "c"},
	)

	flattenedSeq := Flatten2(Of(src1, src2))

	var keys []int
	for k := range flattenedSeq {
		keys = append(keys, k)
	}

	Then(t, "扁平化后的键应符合预期",
		Expect(keys, Equal([]int{0, 1, 2})),
	)
}

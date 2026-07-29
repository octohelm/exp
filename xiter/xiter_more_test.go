package xiter_test

import (
	"slices"
	"testing"
	"time"

	. "github.com/octohelm/x/testing/v2"

	"github.com/octohelm/exp/xiter"
)

func TestSinkAndChannelHelpers(t *testing.T) {
	t.Run("Count", func(t *testing.T) {
		Then(t, "Count 应返回元素数量",
			Expect(xiter.Count(xiter.Of(1, 2, 3, 4)), Equal(4)),
		)
	})

	t.Run("Fold", func(t *testing.T) {
		Then(t, "Fold 应按顺序折叠元素",
			Expect(xiter.Fold(xiter.Of(1, 2, 3, 4), func(a, b int) int { return a + b }), Equal(10)),
		)
	})

	t.Run("Reduce", func(t *testing.T) {
		Then(t, "Reduce 应从初始值开始累积",
			Expect(xiter.Reduce(xiter.Of(1, 2, 3, 4), 10, func(sum, v int) int { return sum + v }), Equal(20)),
		)
	})

	t.Run("Recv", func(t *testing.T) {
		values := make(chan int, 3)
		values <- 1
		values <- 2
		values <- 3
		close(values)

		Then(t, "Recv 应消费完整通道",
			Expect(slices.Collect(xiter.Recv(values)), Equal([]int{1, 2, 3})),
		)
	})
}

func TestDebounceTime(t *testing.T) {
	src := xiter.Seq(func(yield func(int) bool) {
		yield(1)
		time.Sleep(10 * time.Millisecond)
		yield(2)
		time.Sleep(50 * time.Millisecond)
		yield(3)
		time.Sleep(10 * time.Millisecond)
		yield(4)
	})

	Then(t, "DebounceTime 应只输出每个窗口中的最后一个值",
		Expect(slices.Collect(xiter.DebounceTime(src, 20*time.Millisecond)), Equal([]int{2, 4})),
	)
}

func TestOfPair(t *testing.T) {
	t.Run("从 Pair 列表创建 Seq2", func(t *testing.T) {
		seq := xiter.OfPair(
			xiter.Pair[int, string]{K: 1, V: "a"},
			xiter.Pair[int, string]{K: 2, V: "b"},
		)

		m := make(map[int]string)
		for k, v := range seq {
			m[k] = v
		}

		Then(t, "应包含所有键值对",
			Expect(m, Equal(map[int]string{1: "a", 2: "b"})),
		)
	})

	t.Run("空 Pair 列表", func(t *testing.T) {
		seq := xiter.OfPair[int, string]()

		count := 0
		for range seq {
			count++
		}

		Then(t, "空列表应不产生任何元素",
			Expect(count, Equal(0)),
		)
	})
}

func TestSeq2(t *testing.T) {
	t.Run("返回原始 Seq2", func(t *testing.T) {
		src := xiter.OfPair(xiter.Pair[int, int]{K: 1, V: 10})
		seq := xiter.Seq2(src)

		count := 0
		for k, v := range seq {
			count++
			Then(t, "元素应保持不变",
				Expect(k, Equal(1)),
				Expect(v, Equal(10)),
			)
		}
		Then(t, "应产生一个元素",
			Expect(count, Equal(1)),
		)
	})
}

func TestCount2(t *testing.T) {
	t.Run("统计键值对数量", func(t *testing.T) {
		src := xiter.OfPair(
			xiter.Pair[int, string]{K: 1, V: "a"},
			xiter.Pair[int, string]{K: 2, V: "b"},
			xiter.Pair[int, string]{K: 3, V: "c"},
			xiter.Pair[int, string]{K: 4, V: "d"},
		)

		Then(t, "Count2 应返回元素数量",
			Expect(xiter.Count2(src), Equal(4)),
		)
	})

	t.Run("空序列", func(t *testing.T) {
		Then(t, "空序列计数为 0",
			Expect(xiter.Count2(xiter.OfPair[int, string]()), Equal(0)),
		)
	})
}

func TestFold2(t *testing.T) {
	src := xiter.OfPair(
		xiter.Pair[int, string]{K: 1, V: "a"},
		xiter.Pair[int, string]{K: 2, V: "b"},
		xiter.Pair[int, string]{K: 3, V: "c"},
	)

	t.Run("折叠值", func(t *testing.T) {
		result := xiter.Fold2(src, func(acc string, k int, v string) string {
			return acc + v
		})

		Then(t, "Fold2 应按顺序连接值",
			Expect(result, Equal("abc")),
		)
	})
}

func TestReduce2(t *testing.T) {
	src := xiter.OfPair(
		xiter.Pair[int, string]{K: 1, V: "a"},
		xiter.Pair[int, string]{K: 2, V: "b"},
		xiter.Pair[int, string]{K: 3, V: "c"},
	)

	t.Run("从初始值累计值", func(t *testing.T) {
		result := xiter.Reduce2(src, "prefix_", func(acc string, k int, v string) string {
			return acc + v
		})

		Then(t, "Reduce2 应从初始值开始累积",
			Expect(result, Equal("prefix_abc")),
		)
	})
}

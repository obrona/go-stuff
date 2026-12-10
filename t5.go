//go:build ignore

package main

import (
	"fmt"
	"math/rand"
)

type SegTree struct {
	len  int
	tree []int
	lazy []int
}

func NewSegTree(n int) *SegTree {
	return &SegTree{
		len:  n,
		tree: make([]int, 4*n),
		lazy: make([]int, 4*n),
	}
}

func mid(s int, e int) int {
	return s + (e-s)>>1
}

func left(p int) int {
	return (p << 1) + 1
}

func right(p int) int {
	return (p << 1) + 2
}

func (st *SegTree) push_down(p int, s int, e int) {
	if s == e || st.lazy[p] == 0 {
		return
	}
	m := mid(s, e)
	lz := st.lazy[p]

	st.tree[left(p)] += lz * (m - s + 1)
	st.lazy[left(p)] += lz

	st.tree[right(p)] += lz * (e - m)
	st.lazy[right(p)] += lz

	st.lazy[p] = 0
}

func (st *SegTree) Build(arr []int) {
	var build func(p int, s int, e int) int
	build = func(p int, s int, e int) int {
		if s == e {
			st.tree[p] = arr[s]
			return st.tree[p]
		}

		m := mid(s, e)
		st.tree[p] = build(left(p), s, m) + build(right(p), m+1, e)
		return st.tree[p]
	}

	build(0, 0, st.len-1)
}

func (st *SegTree) RangeAdd(l int, r int, val int) {
	var range_add func(int, int, int, int, int, int)
	range_add = func(l int, r int, val int, p int, s int, e int) {
		st.push_down(p, s, e)

		if s == l && e == r {
			st.tree[p] += (r - l + 1) * val
			st.lazy[p] += val
			return
		}

		st.tree[p] += (r - l + 1) * val
		m := mid(s, e)
		if r <= m {
			range_add(l, r, val, left(p), s, m)
		} else if l > m {
			range_add(l, r, val, right(p), m+1, e)
		} else {
			range_add(l, m, val, left(p), s, m)
			range_add(m+1, r, val, right(p), m+1, e)
		}
	}

	range_add(l, r, val, 0, 0, st.len-1)
}

func (st *SegTree) RangeQuery(l int, r int) int {
	var range_query func(int, int, int, int, int) int
	range_query = func(l int, r int, p int, s int, e int) int {
		st.push_down(p, s, e)

		if s == l && e == r {
			return st.tree[p]
		}

		m := mid(s, e)
		if r <= m {
			return range_query(l, r, left(p), s, m)
		} else if l > m {
			return range_query(l, r, right(p), m+1, e)
		} else {
			return range_query(l, m, left(p), s, m) + range_query(m+1, r, right(p), m+1, e)
		}
	}

	return range_query(l, r, 0, 0, st.len-1)
}

// ---------- tests ----------

type op struct {
	add  bool // true: RangeAdd(l, r, val); false: RangeQuery(l, r) == want
	l, r int
	val  int
	want int
}

type testCase struct {
	name string
	arr  []int
	ops  []op
}

func add(l, r, val int) op    { return op{add: true, l: l, r: r, val: val} }
func query(l, r, want int) op { return op{l: l, r: r, want: want} }

var testCases = []testCase{
	{
		name: "single element",
		arr:  []int{5},
		ops:  []op{query(0, 0, 5), add(0, 0, 3), query(0, 0, 8), add(0, 0, -10), query(0, 0, -2)},
	},
	{
		name: "build only, no updates",
		arr:  []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
		ops:  []op{query(0, 9, 45), query(0, 0, 0), query(9, 9, 9), query(3, 6, 18), query(4, 5, 9)},
	},
	{
		name: "original example",
		arr:  []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
		ops:  []op{add(1, 3, 10), query(1, 4, 40), query(0, 9, 75), query(4, 9, 39)},
	},
	{
		name: "add whole range",
		arr:  []int{1, 1, 1, 1, 1, 1, 1},
		ops:  []op{add(0, 6, 2), query(0, 6, 21), query(2, 4, 9), query(6, 6, 3)},
	},
	{
		name: "overlapping adds",
		arr:  []int{0, 0, 0, 0, 0, 0, 0, 0},
		ops: []op{
			add(0, 4, 1), add(2, 7, 2), add(3, 3, 5),
			// arr = [1 1 3 8 3 2 2 2]
			query(0, 7, 22), query(3, 3, 8), query(0, 1, 2), query(2, 5, 16), query(5, 7, 6),
		},
	},
	{
		name: "point updates at both ends",
		arr:  []int{10, 20, 30, 40, 50},
		ops:  []op{add(0, 0, 1), add(4, 4, -50), query(0, 4, 101), query(0, 0, 11), query(4, 4, 0), query(1, 3, 90)},
	},
	{
		name: "negative values",
		arr:  []int{-5, 3, -2, 7, 0, -1},
		ops:  []op{query(0, 5, 2), add(1, 4, -3), query(0, 5, -10), query(2, 3, -1)},
	},
	{
		name: "queries between nested lazy updates",
		arr:  []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11},
		ops: []op{
			add(0, 10, 1), query(5, 5, 7),
			add(3, 7, 2), query(0, 10, 87), query(2, 4, 19),
			add(4, 4, 100), query(4, 4, 108), query(0, 10, 187),
		},
	},
}

func runCase(tc testCase) bool {
	st := NewSegTree(len(tc.arr))
	st.Build(tc.arr)
	for i, o := range tc.ops {
		if o.add {
			st.RangeAdd(o.l, o.r, o.val)
			continue
		}
		if got := st.RangeQuery(o.l, o.r); got != o.want {
			fmt.Printf("FAIL %s: op %d RangeQuery(%d, %d) = %d, want %d\n", tc.name, i, o.l, o.r, got, o.want)
			return false
		}
	}
	fmt.Printf("PASS %s\n", tc.name)
	return true
}

// randomized check against a plain slice
func runRandom(iters int) bool {
	rng := rand.New(rand.NewSource(1))
	for it := 0; it < iters; it++ {
		n := rng.Intn(30) + 1
		a := make([]int, n)
		for i := range a {
			a[i] = rng.Intn(200) - 100
		}
		st := NewSegTree(n)
		st.Build(a)
		for q := 0; q < 100; q++ {
			l := rng.Intn(n)
			r := l + rng.Intn(n-l)
			if rng.Intn(2) == 0 {
				v := rng.Intn(100) - 50
				st.RangeAdd(l, r, v)
				for i := l; i <= r; i++ {
					a[i] += v
				}
				continue
			}
			want := 0
			for i := l; i <= r; i++ {
				want += a[i]
			}
			if got := st.RangeQuery(l, r); got != want {
				fmt.Printf("FAIL random: n=%d RangeQuery(%d, %d) = %d, want %d\n", n, l, r, got, want)
				return false
			}
		}
	}
	fmt.Printf("PASS random (%d trees x 100 ops)\n", iters)
	return true
}

func main() {
	passed, total := 0, 0
	for _, tc := range testCases {
		total++
		if runCase(tc) {
			passed++
		}
	}
	total++
	if runRandom(1000) {
		passed++
	}
	fmt.Printf("\n%d/%d passed\n", passed, total)
}

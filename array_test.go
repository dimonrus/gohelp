package gohelp

import (
	"fmt"
	"math"
	"math/rand"
	"reflect"
	"testing"
)

func getRandomSlices(l int, slice ...[]int) [][]int {
	for i := range slice {
		slice[i] = make([]int, l)
		for j := 0; j < l; j++ {
			slice[i][j] = GetRndNumber(l/10, (l/10)*2)
		}
	}
	return slice
}

func TestIndex(t *testing.T) {
	t.Run("index_1", func(t *testing.T) {
		var slice = []int32{10, 20, 20, 30, 40, 40, 70}
		if Index(20, slice) != 1 {
			t.Fatal("index_1 index must be 1")
		}
	})

	t.Run("index_m1", func(t *testing.T) {
		var slice = []int32{10, 20, 20, 30, 40, 40, 70}
		if Index(21, slice) != -1 {
			t.Fatal("index_m1 index must be -1")
		}
	})

	t.Run("index_6", func(t *testing.T) {
		var slice = []int32{10, 20, 20, 30, 40, 40, 70}
		if Index(70, slice) != 6 {
			t.Fatal("index_6 index must be 6")
		}
	})

}

func TestExistsInArray(t *testing.T) {
	t.Run("int32", func(t *testing.T) {
		var slice = []int32{10, 20, 20, 30, 40, 40, 70}
		if !ExistsInArray(int32(10), slice) {
			t.Fatal("Must exists")
		}
	})

	t.Run("uint32", func(t *testing.T) {
		var slice = []uint32{10, 20, 20, 30, 40, 40, 70}
		if !ExistsInArray(uint32(20), slice) {
			t.Fatal("Must exists")
		}
	})

	t.Run("string", func(t *testing.T) {
		var slice = []string{"any", "foo", "bar", "baz"}
		if !ExistsInArray("baz", slice) {
			t.Fatal("Must exists")
		}
	})
}

func BenchmarkImplode(b *testing.B) {
	data := []int{10, 20, 30, 40, 50}
	for i := 0; i < b.N; i++ {
		Implode(data, ",")
	}
	b.ReportAllocs()
}

func TestImplode(t *testing.T) {
	data := []string{"10", "20", "30", "40", "50"}
	if Implode(data, ",") != "10,20,30,40,50" {
		t.Fatal("Wrong logic")
	}
}

func TestArrayIntersect(t *testing.T) {
	t.Run("string", func(t *testing.T) {
		data := []string{"10", "20", "30", "40", "50"}
		dataTarget := []string{"30", "50"}

		var intersect, removed = ArrayIntersect(data, dataTarget)
		if removed != 3 {
			t.Fatal("count must be 2")
		}
		if len(intersect) != 2 {
			t.Fatal("len must be 2")
		}
		if intersect[0] != "30" {
			t.Fatal("must be a 30")
		}
	})

	t.Run("int64", func(t *testing.T) {
		data := []int64{10, 20, 30, 40, 50}
		dataTarget := []int64{30, 50}

		var intersect, removed = ArrayIntersect[int64](data, dataTarget)
		if removed != 3 {
			t.Fatal("count must be 2")
		}
		if len(intersect) != 2 {
			t.Fatal("len must be 2")
		}
		if intersect[0] != 30 {
			t.Fatal("must be a 30")
		}
	})

	t.Run("uint32", func(t *testing.T) {
		data := []uint32{10, 20, 30, 40, 50}
		dataTarget := []uint32{30, 50}

		var intersect, removed = ArrayIntersect[uint32](data, dataTarget)
		if removed != 3 {
			t.Fatal("count must be 2")
		}
		if len(intersect) != 2 {
			t.Fatal("len must be 2")
		}
		if intersect[0] != 30 {
			t.Fatal("must be a 30")
		}
	})
}

func TestAppendUnique(t *testing.T) {
	t.Run("uint32", func(t *testing.T) {
		data := []uint32{10, 20, 30, 40, 50}
		dataTarget := []uint32{30, 50}

		var unique = AppendUnique[uint32](dataTarget, data...)
		if len(unique) != 5 {
			t.Fatal("len must be 5")
		}
		if unique[0] != 30 {
			t.Fatal("must be a 10")
		}
		if unique[4] != 40 {
			t.Fatal("must be a 10")
		}
	})

	t.Run("string", func(t *testing.T) {
		data := []string{"10", "20", "30", "40", "50"}
		dataTarget := []string{"30", "50"}

		var unique = AppendUnique[string](dataTarget, data...)
		if len(unique) != 5 {
			t.Fatal("len must be 5")
		}
		if unique[0] != "30" {
			t.Fatal("must be a 10")
		}
		if unique[4] != "40" {
			t.Fatal("must be a 10")
		}
	})

	t.Run("int64", func(t *testing.T) {
		data := []int64{10, 20, 30, 40, 50}
		dataTarget := []int64{30, 50}

		var unique = AppendUnique[int64](dataTarget, data...)
		if len(unique) != 5 {
			t.Fatal("len must be 5")
		}
		if unique[0] != 30 {
			t.Fatal("must be a 10")
		}
		if unique[4] != 40 {
			t.Fatal("must be a 10")
		}
	})

	t.Run("uintptr", func(t *testing.T) {
		data := []uintptr{10, 20, 30, 40, 50}
		dataTarget := []uintptr{30, 50}

		var unique = AppendUnique[uintptr](dataTarget, data...)
		if len(unique) != 5 {
			t.Fatal("len must be 5")
		}
		if unique[0] != 30 {
			t.Fatal("must be a 10")
		}
		if unique[4] != 40 {
			t.Fatal("must be a 10")
		}
	})

	t.Run("byte", func(t *testing.T) {
		data := []byte{10, 20, 30, 40, 50}
		dataTarget := []byte{30, 50}

		var unique = AppendUnique[byte](dataTarget, data...)
		if len(unique) != 5 {
			t.Fatal("len must be 5")
		}
		if unique[0] != 30 {
			t.Fatal("must be a 10")
		}
		if unique[4] != 40 {
			t.Fatal("must be a 10")
		}
	})

	t.Run("rune", func(t *testing.T) {
		data := []rune{10, 20, 30, 40, 50}
		dataTarget := []rune{30, 50}

		var unique = AppendUnique[rune](dataTarget, data...)
		if len(unique) != 5 {
			t.Fatal("len must be 5")
		}
		if unique[0] != 30 {
			t.Fatal("must be a 10")
		}
		if unique[4] != 40 {
			t.Fatal("must be a 10")
		}
	})
}

func TestUniqueLeft(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		data := []int{10, 10, 30, 30}
		dataTarget := []int{30, 30, 50}

		var unique = UniqueLeft[int](dataTarget, data)
		if len(unique) != 1 {
			t.Fatal("len must be 1")
		}
		if unique[0] != 50 {
			t.Fatal("must be a 50")
		}
	})
}

func BenchmarkUniqueLeft(b *testing.B) {
	var l = 1_000_000
	var left = make([]int, l)
	var right = make([]int, l)
	for k := 0; k < l; k++ {
		left[k] = GetRndNumber(l/10, (l/10)*2)
		right[k] = GetRndNumber(l/10, (l/10)*2)
	}
	b.Run("big", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			UniqueLeft[int](left, right)
		}
		b.ReportAllocs()
	})
}

func TestUnique(t *testing.T) {
	t.Run("int", func(t *testing.T) {
		data := []int{10, 10, 30, 30}
		dataTarget := []int{30, 30, 50}

		var unique = Unique[int](dataTarget, data)
		if len(unique) != 3 {
			t.Fatal("len must be 3")
		}
		if unique[0] != 30 {
			t.Fatal("must be a 30")
		}
	})
}

// goos: darwin
// goarch: arm64
// pkg: github.com/dimonrus/gohelp
// cpu: Apple M5
// BenchmarkUnique
// BenchmarkUnique-10    	  126699	      8524 ns/op	   81729 B/op	      12 allocs/op
func BenchmarkUnique(b *testing.B) {
	var l = 100_000
	var left = make([]int, l)
	var right = make([]int, l)
	for k := 0; k < l; k++ {
		left[k] = GetRndNumber(l/10, (l/10)*2)
		right[k] = GetRndNumber(l/10, (l/10)*2)
	}
	for i := 0; i < b.N; i++ {
		Unique[int](left, right)
	}
	b.ReportAllocs()
}

func TestFilter(t *testing.T) {
	type My struct {
		One int
		Two bool
	}
	var bb = []My{{10, true}, {20, false}, {30, false}, {40, true}}
	result := Filter(bb, func(s My) bool {
		return s.Two
	})
	if len(result) != 2 {
		t.Fatal("logic is incorrect")
	}
}

func TestReduce(t *testing.T) {
	type My struct {
		One int
		Two bool
	}
	var bb = []My{{10, true}, {20, false}, {30, false}, {40, true}}
	result := Reduce(1, bb, func(d int, s My) int {
		return d * s.One
	})
	if result != 240000 {
		t.Fatal("reduce is not properly works")
	}
}

func TestMap(t *testing.T) {
	type My struct {
		One int
		Two bool
	}
	var bb = []My{{10, true}, {20, false}, {30, false}, {40, true}}
	result := Map(bb, func(s My) int {
		return s.One + 1
	})

	if len(result) != 4 {
		t.Fatal("result is wrong")
	}
	if result[0] != 11 {
		t.Fatal("result is wrong")
	}
}

func BenchmarkMap(b *testing.B) {
	type My struct {
		One int
		Two bool
	}
	var bb = []My{{10, true}, {20, false}, {30, false}, {40, true}}
	for i := 0; i < b.N; i++ {
		Map(bb, func(s My) int {
			return s.One + 1
		})
	}
	b.ReportAllocs()
}

func TestEach(t *testing.T) {
	type My struct {
		One int
		Two bool
	}
	var bb = []My{{10, true}, {20, false}, {30, false}, {40, true}}
	Each(bb, func(s My) {
		fmt.Println(s.One, s.Two)
	})
}

func uniqueCompare(a, b []int32) (common []int32, removed []int32, added []int32) {
	if len(b) == 0 {
		return
	}
	for _, va := range a {
		var found bool
		for _, vb := range b {
			if va == vb {
				common = AppendUnique(common, va)
				found = true
				break
			}
		}
		if !found {
			removed = AppendUnique(removed, va)
		}
	}
	for _, vb := range b {
		var found bool
		for _, va := range a {
			if va == vb {
				found = true
				break
			}
		}
		if !found {
			added = AppendUnique(added, vb)
		}
	}
	return
}

func TestUniqueCompare(t *testing.T) {
	t.Run("simple", func(t *testing.T) {
		a := []int32{10, 2, 3, 4, 7, 8, 9, 2, 3}
		b := []int32{1, 3, 44, 11, 9, 11}
		a1, b1, c1 := uniqueCompare(a, b)
		t.Log(a1, b1, c1)
		a, b, c := UniqueCompare(a, b)
		t.Log(a, b, c)
		if len(a1) != len(a) {
			t.Fatal("wrong common")
		}
		if a1[0] != a[0] {
			t.Fatal("wrong common first")
		}
		if a1[1] != a[1] {
			t.Fatal("wrong common last")
		}

		if len(b1) != len(b) {
			t.Fatal("wrong removed")
		}
		if b1[0] != b[0] {
			t.Fatal("wrong removed first")
		}
		if b1[4] != b[4] {
			t.Fatal("wrong removed last")
		}

		if len(c1) != len(c) {
			t.Fatal("wrong added")
		}
		if c1[0] != c[0] {
			t.Fatal("wrong added first")
		}
		if c1[2] != c[2] {
			t.Fatal("wrong added last")
		}
	})
	t.Run("left", func(t *testing.T) {
		a := []int32{10, 2}
		b := []int32{}
		a1, b1, c1 := uniqueCompare(a, b)
		t.Log(a1, b1, c1)
		a, b, c := UniqueCompare(a, b)
		t.Log(a, b, c)
		if len(a1) != len(a) {
			t.Fatal("wrong common")
		}
		if len(a) != 0 {
			t.Fatal("wrong common")
		}
		if len(b) != 0 {
			t.Fatal("wrong removed")
		}
		if len(c) != 0 {
			t.Fatal("wrong added")
		}
	})
	t.Run("right", func(t *testing.T) {
		a := []int32{}
		b := []int32{10, 2}
		a1, b1, c1 := uniqueCompare(a, b)
		t.Log(a1, b1, c1)
		a, b, c := UniqueCompare(a, b)
		t.Log(a, b, c)
		if len(a1) != len(a) {
			t.Fatal("wrong common")
		}
		if len(a) != 0 {
			t.Fatal("wrong common")
		}
		if len(b) != 0 {
			t.Fatal("wrong removed")
		}
		if len(c) != 2 {
			t.Fatal("wrong added")
		}
	})
	t.Run("all unique", func(t *testing.T) {
		a := []int32{1}
		b := []int32{10, 2, 3}
		a1, b1, c1 := uniqueCompare(a, b)
		t.Log(a1, b1, c1)
		a, b, c := UniqueCompare(a, b)
		t.Log(a, b, c)
		if len(a1) != len(a) {
			t.Fatal("wrong common")
		}
		if len(a) != 0 {
			t.Fatal("wrong common")
		}
		if len(b) != 1 {
			t.Fatal("wrong removed")
		}
		if len(c) != 3 {
			t.Fatal("wrong added")
		}
	})
	t.Run("equal", func(t *testing.T) {
		a := []int32{10}
		b := []int32{10}
		a1, b1, c1 := uniqueCompare(a, b)
		t.Log(a1, b1, c1)
		a, b, c := UniqueCompare(a, b)
		t.Log(a, b, c)
		if len(a1) != len(a) {
			t.Fatal("wrong common")
		}
		if len(a) != 1 {
			t.Fatal("wrong common")
		}
		if len(b) != 0 {
			t.Fatal("wrong removed")
		}
		if len(c) != 0 {
			t.Fatal("wrong added")
		}
	})
}

// goos: darwin
// goarch: arm64
// pkg: github.com/dimonrus/gohelp
// cpu: Apple M5
// BenchmarkUniqueCompare
// BenchmarkUniqueCompare-10    	   15379	     74760 ns/op	   24582 B/op	       1 allocs/op
func BenchmarkUniqueCompare(b *testing.B) {
	var l = 1_000
	var left = make([]int, l)
	var right = make([]int, l)
	for k := 0; k < l; k++ {
		left[k] = GetRndNumber(l/10, (l/10)*2)
		right[k] = GetRndNumber(l/10, (l/10)*2)
	}
	for i := 0; i < b.N; i++ {
		UniqueCompare(left, right)
	}
	b.ReportAllocs()
}

func TestAppendUniqueNew(t *testing.T) {
	tests := []struct {
		name   string
		slice  []int
		values []int
		want   []int
	}{
		{"nil, no values", nil, nil, nil},
		{"empty slice, no values", []int{}, nil, []int{}},
		{"no values", []int{1, 2}, nil, []int{1, 2}},
		{"nil + one value", nil, []int{1}, []int{1}},
		{"one exists", []int{1, 2}, []int{2}, []int{1, 2}},
		{"one new", []int{1, 2}, []int{3}, []int{1, 2, 3}},
		{"all new", []int{1}, []int{2, 3, 4}, []int{1, 2, 3, 4}},
		{"all exists", []int{1, 2, 3}, []int{3, 2, 1}, []int{1, 2, 3}},
		{"combine", []int{1, 2, 3}, []int{3, 4, 2, 5}, []int{1, 2, 3, 4, 5}},
		{"duplicate in values", []int{1}, []int{2, 2, 3, 2, 3}, []int{1, 2, 3}},
		{"nil with duplicate", nil, []int{1, 1, 1}, []int{1}},
		{"duplicate saved", []int{1, 1}, []int{1, 2}, []int{1, 1, 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := AppendUnique(tt.slice, tt.values...)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAppendUniqueStrings(t *testing.T) {
	got := AppendUnique([]string{"a", "b"}, "b", "c", "a", "d", "c")
	want := []string{"a", "b", "c", "d"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestAppendUniqueStructs(t *testing.T) {
	type point struct{ X, Y int }
	got := AppendUnique([]point{{1, 2}}, point{1, 2}, point{3, 4}, point{3, 4})
	want := []point{{1, 2}, {3, 4}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestAppendUniqueNaN(t *testing.T) {
	nan := math.NaN()
	for _, n := range []int{2, mapThreshold + 10} {
		vals := make([]float64, n)
		for i := range vals {
			vals[i] = nan
		}
		got := AppendUnique([]float64{1}, vals...)
		if len(got) != 1+n {
			t.Fatalf("n=%d: len=%d, want %d", n, len(got), 1+n)
		}
	}
}

func TestAppendUniqueUsesCapacity(t *testing.T) {
	buf := make([]int, 2, 10)
	buf[0], buf[1] = 1, 2
	got := AppendUnique(buf, 2, 3, 4)
	if !reflect.DeepEqual(got, []int{1, 2, 3, 4}) {
		t.Fatalf("got %v", got)
	}
	if &got[0] != &buf[0] {
		t.Fatal("backing array expected")
	}
}

func TestAppendUniqueDoesNotMutateValues(t *testing.T) {
	values := []int{3, 3, 4, 1}
	cp := append([]int(nil), values...)
	AppendUnique([]int{1}, values...)
	if !reflect.DeepEqual(values, cp) {
		t.Fatalf("values changes: %v", values)
	}
}

func TestImplementationsMatchReference(t *testing.T) {
	rng := rand.New(rand.NewSource(42))
	for iter := 0; iter < 2000; iter++ {
		n, m := rng.Intn(50), rng.Intn(200)
		domain := 1 + rng.Intn(100)
		slice := make([]int, n)
		for i := range slice {
			slice[i] = rng.Intn(domain)
		}
		values := make([]int, m)
		for i := range values {
			values[i] = rng.Intn(domain)
		}
		want := reference(slice, values)

		cp := func() []int { return append([]int(nil), slice...) }
		for name, got := range map[string][]int{
			"public": AppendUnique(cp(), values...),
			"linear": appendUniqueLinear(cp(), values),
			"map":    appendUniqueMap(cp(), values),
		} {
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("iter %d, %s:\n got  %v\n want %v", iter, name, got, want)
			}
		}
	}
}

func TestAppendUniqueAllocs(t *testing.T) {
	existing := []int{1, 2, 3, 4, 5}

	check := func(name string, max float64, f func()) {
		t.Helper()
		if got := testing.AllocsPerRun(100, f); got > max {
			t.Errorf("%s: %v allocs, want <= %v", name, got, max)
		}
	}

	check("nothing to add", 0, func() { AppendUnique(existing, 1, 2, 3) })
	check("one value, duplicate", 0, func() { AppendUnique(existing, 3) })
	roomy := make([]int, 5, 20)
	copy(roomy, existing)
	check("capacity allows", 0, func() {
		AppendUnique(roomy, 6, 7, 8, 6)
	})
	tight := make([]int, 0, 1)
	check("one time grow", 1, func() {
		AppendUnique(tight, 1, 2, 3, 4, 5, 6, 7, 8)
	})
}

// reference — check method.
func reference[T comparable](slice []T, values []T) []T {
	out := append([]T(nil), slice...)
	for _, v := range values {
		found := false
		for _, o := range out {
			if o == v {
				found = true
				break
			}
		}
		if !found {
			out = append(out, v)
		}
	}
	return out
}

func FuzzAppendUnique(f *testing.F) {
	f.Add([]byte{1, 2, 3}, []byte{3, 4, 4, 5})
	f.Fuzz(func(t *testing.T, a, b []byte) {
		got := AppendUnique(append([]byte(nil), a...), b...)
		want := reference(a, b)
		if len(got) != len(want) {
			t.Fatalf("len %d != %d", len(got), len(want))
		}
		for i := range got {
			if got[i] != want[i] {
				t.Fatalf("got %v, want %v", got, want)
			}
		}
	})
}

// naiveMap — classic: map on slice + append for each element.
func naiveMap[T comparable](slice []T, values ...T) []T {
	exists := make(map[T]struct{}, len(slice))
	for _, s := range slice {
		exists[s] = struct{}{}
	}
	for _, v := range values {
		if _, ok := exists[v]; !ok {
			exists[v] = struct{}{}
			slice = append(slice, v)
		}
	}
	return slice
}

// naiveLinear — linear search + append on each element.
func naiveLinear[T comparable](slice []T, values ...T) []T {
	for _, v := range values {
		found := false
		for _, s := range slice {
			if s == v {
				found = true
				break
			}
		}
		if !found {
			slice = append(slice, v)
		}
	}
	return slice
}

// genInts return n unique numbers, from start.
func genInts(n, start int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = start + i
	}
	return s
}

// genValues gen m values; dupRatio — publicate rating
func genValues(n, m int, dupRatio float64) []int {
	rng := rand.New(rand.NewSource(1))
	v := make([]int, m)
	next := n
	for i := range v {
		if n > 0 && rng.Float64() < dupRatio {
			v[i] = rng.Intn(n)
		} else {
			v[i] = next
			next++
		}
	}
	return v
}

type impl struct {
	name string
	fn   func([]int, ...int) []int
}

var impls = []impl{
	{"AppendUnique", AppendUnique[int]},
	{"naiveMap", naiveMap[int]},
	{"naiveLinear", naiveLinear[int]},
}

func BenchmarkAppendUnique(b *testing.B) {
	cases := []struct {
		n, m int
		dup  float64
	}{
		{0, 1, 0},
		{10, 1, 0.5},
		{10, 5, 0.5},
		{100, 10, 0.5},
		{100, 10, 1.0},
		{100, 50, 0.5},
		{1000, 10, 0.5},
		{1000, 100, 0.5},
		{1000, 1000, 0.5},
		{100_000, 5, 0.5},
		{100_000, 1000, 0.5},
	}
	for _, c := range cases {
		base := genInts(c.n, 0)
		values := genValues(c.n, c.m, c.dup)
		for _, im := range impls {
			name := fmt.Sprintf("n=%d/m=%d/dup=%.0f%%/%s", c.n, c.m, c.dup*100, im.name)
			b.Run(name, func(b *testing.B) {
				b.ReportAllocs()
				src := base[:len(base):len(base)]
				for i := 0; i < b.N; i++ {
					_ = im.fn(src, values...)
				}
			})
		}
	}
}

// Подбор mapThreshold: compare internal way on grow m.
func BenchmarkThreshold(b *testing.B) {
	for _, n := range []int{100, 10_000} {
		base := genInts(n, 0)
		for _, m := range []int{8, 16, 32, 64, 128, 256} {
			values := genValues(n, m, 0.5)
			b.Run(fmt.Sprintf("n=%d/m=%d/linear", n, m), func(b *testing.B) {
				b.ReportAllocs()
				src := base[:n:n]
				for i := 0; i < b.N; i++ {
					_ = appendUniqueLinear(src, values)
				}
			})
			b.Run(fmt.Sprintf("n=%d/m=%d/map", n, m), func(b *testing.B) {
				b.ReportAllocs()
				src := base[:n:n]
				for i := 0; i < b.N; i++ {
					_ = appendUniqueMap(src, values)
				}
			})
		}
	}
}

func BenchmarkAppendUniqueStrings(b *testing.B) {
	base := make([]string, 100)
	for i := range base {
		base[i] = fmt.Sprintf("item-%d", i)
	}
	values := make([]string, 10)
	for i := range values {
		values[i] = fmt.Sprintf("item-%d", i*20)
	}
	b.Run("AppendUnique", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = AppendUnique(base[:100:100], values...)
		}
	})
	b.Run("naiveMap", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = naiveMap(base[:100:100], values...)
		}
	})
}

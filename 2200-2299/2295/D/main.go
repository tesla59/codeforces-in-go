// https://codeforces.com/problemset/problem/2295/D

package main

import (
	"bufio"
	"cmp"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
)

const (
	MaxInt = math.MaxInt
	MinInt = math.MinInt
)

type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

type Real interface {
	Integer | ~float32 | ~float64
}

var (
	in  = bufio.NewScanner(os.Stdin)
	out = bufio.NewWriter(os.Stdout)
	_   = slices.Sort[[]int]
	_   = cmp.Compare[int]
)

func init() {
	in.Split(bufio.ScanWords)
	const maxBuf = 1024 * 1024
	in.Buffer(make([]byte, maxBuf), maxBuf)
}

func readInt() int {
	in.Scan()
	x, _ := strconv.Atoi(in.Text())
	return x
}

func readInt64() int64 {
	in.Scan()
	x, _ := strconv.ParseInt(in.Text(), 10, 64)
	return x
}

func readStr() string {
	in.Scan()
	return in.Text()
}

func readSlice(n int) []int {
	v := make([]int, n)
	for i := range n {
		v[i] = readInt()
	}
	return v
}

func print(args ...any) {
	fmt.Fprint(out, args...)
}

func println(args ...any) {
	fmt.Fprintln(out, args...)
}

func printSlice[T any](s []T) {
	for i, v := range s {
		if i > 0 {
			out.WriteByte(' ')
		}
		fmt.Fprint(out, v)
	}
	out.WriteByte('\n')
}

func abs[T Real](x T) T {
	if x < 0 {
		return -x
	}
	return x
}

func gcd[T Integer](a, b T) T {
	a, b = abs(a), abs(b)
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func lcm[T Integer](a, b T) T {
	return abs(a / gcd(a, b) * b)
}

func solve() {
	n := readInt()
	str := readStr()

	streak := 1
	ans := 0
	for i := 1; i < n; i++ {
		if str[i-1] == 'L' {
			if str[i] == 'R' {
				ans += streak
				streak++
				continue
			}
			if str[i] == 'L' {
				streak++
				continue
			}
			if str[i] == 'U' || str[i] == 'D' {
				streak = 1
				continue
			}
		}
		if str[i-1] == 'R' {
			if str[i] == 'L' {
				ans += streak
				streak++
				continue
			}
			if str[i] == 'R' {
				streak++
				continue
			}
			if str[i] == 'U' || str[i] == 'D' {
				streak = 1
				continue
			}
		}

		if str[i-1] == 'D' {
			if str[i] == 'U' {
				ans += streak
				streak++
				continue
			}
			if str[i] == 'D' {
				streak++
				continue
			}
			if str[i] == 'R' || str[i] == 'L' {
				streak = 1
				continue
			}
		}
		if str[i-1] == 'U' {
			if str[i] == 'D' {
				ans += streak
				streak++
				continue
			}
			if str[i] == 'U' {
				streak++
				continue
			}
			if str[i] == 'L' || str[i] == 'R' {
				streak = 1
				continue
			}
		}
	}
	println(ans)
}

func main() {
	defer out.Flush()
	t := 1
	// if multiple test cases:
	t = readInt()
	for ; t > 0; t-- {
		solve()
	}
}

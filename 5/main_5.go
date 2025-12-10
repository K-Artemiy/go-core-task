package main

import (
	"fmt"
)

func intersect(first, second []int) (bool, []int) {
	if len(first) == 0 || len(second) == 0 {
		return false, []int{}
	}

	set := make(map[int]struct{}, len(second))
	for _, v := range second {
		set[v] = struct{}{}
	}

	seen := make(map[int]struct{})
	res := make([]int, 0, min(len(first), len(second)))

	for _, v := range first {
		if _, ok := set[v]; ok {
			if _, already := seen[v]; !already {
				seen[v] = struct{}{}
				res = append(res, v)
			}
		}
	}

	return len(res) > 0, res
}

func main() {
	a := []int{65, 3, 58, 678, 64}
	b := []int{64, 2, 3, 43}

	has, vals := intersect(a, b)
	fmt.Println("has intersection:", has)
	fmt.Println("values:", vals)
}

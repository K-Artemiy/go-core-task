package main

import "fmt"

func diffSlices(first, second []string) []string {
	if len(first) == 0 {
		return nil
	}
	if len(second) == 0 {
		res := make([]string, len(first))
		copy(res, first)
		return res
	}

	set := make(map[string]struct{}, len(second))
	for _, v := range second {
		set[v] = struct{}{}
	}

	res := make([]string, 0, len(first))
	for _, v := range first {
		if _, exists := set[v]; !exists {
			res = append(res, v)
		}
	}

	return res
}

func main() {
	slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
	slice2 := []string{"banana", "date", "fig"}

	diff := diffSlices(slice1, slice2)
	fmt.Println("Только в первом слайсе:", diff)
}

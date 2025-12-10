package main

import (
	"fmt"
	"math/rand"
	"slices"
)

func generateOriginalSlice(n int) []int {
	res := make([]int, n)
	for i := range res {
		res[i] = rand.Intn(100)
	}
	return res
}

func sliceExample(nums []int) []int {
	res := make([]int, 0, len(nums))
	for _, v := range nums {
		if v&1 == 0 {
			res = append(res, v)
		}
	}
	return res
}

func addElements(nums []int, x int) []int {
	return append(nums, x)
}

func copySlice(nums []int) []int {
	if nums == nil {
		return nil
	}
	cp := make([]int, len(nums))
	copy(cp, nums)
	return cp
}

func removeElement(nums []int, i int) []int {
	if i < 0 || i >= len(nums) {
		return nums
	}
	return slices.Delete(nums, i, i+1)
}

func main() {
	originalSlice := generateOriginalSlice(10)
	fmt.Println("originalSlice:", originalSlice)

	evens := sliceExample(originalSlice)
	fmt.Println("Чётные числа:", evens)

	withAdded := addElements(originalSlice, 100)
	fmt.Println("Слайс с добавленным элементом:", withAdded)

	copied := copySlice(originalSlice)
	originalSlice[0] = -1
	fmt.Println("Изменённый оригинальный слайс:", originalSlice)
	fmt.Println("Копия слайса (до изменений):", copied)

	withoutIdx := removeElement(originalSlice, 3)
	fmt.Println("Слайс без элемента 3:", withoutIdx)
}

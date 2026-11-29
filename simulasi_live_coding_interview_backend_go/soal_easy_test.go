package main

import (
	"fmt"
	"testing"
)

func moveZeroes(nums []int) {
	left := 0
	for right, num := range nums {
		if num != 0 {
			nums[left], nums[right] = nums[right], nums[left]
			left++
		}
	}
}

func intersection(a, b []int) []int {
	if len(a) == 0 || len(b) == 0 {
		return []int{}
	}

	mapA := make(map[int]int, 0)
	for _, v := range a {
		mapA[v] = 0
	}

	for _, v := range b {
		if _, ok := mapA[v]; ok {
			mapA[v]++
		}
	}

	res := make([]int, 0)
	for key, value := range mapA {
		if value > 0 {
			res = append(res, key)
		}
	}

	return res
}

func TestEasy(t *testing.T) {
	a := []int{1, 2, 2, 3}
	b := []int{2, 3, 3, 4}

	res := intersection(a, b)
	fmt.Println(res)
}

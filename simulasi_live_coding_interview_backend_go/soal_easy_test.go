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

func TestEasy(t *testing.T) {
	nums := []int{}
	moveZeroes(nums)
	fmt.Println(nums)
}

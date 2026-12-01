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

type MyQueue struct {
	inStack  []int
	outStack []int
}

func NewMyQueue() *MyQueue {
	return &MyQueue{
		inStack:  make([]int, 0),
		outStack: make([]int, 0),
	}
}

func (q *MyQueue) Push(x int) {
	q.inStack = append(q.inStack, x)
}
func (q *MyQueue) Pop() int {
	if q.Empty() {
		return 0
	}

	q.shiftStacks()

	out := q.outStack[len(q.outStack)-1]
	q.outStack = q.outStack[:len(q.outStack)-1]
	return out
}
func (q *MyQueue) Peek() int {
	if q.Empty() {
		return 0
	}

	q.shiftStacks()

	return q.outStack[len(q.outStack)-1]
}
func (q *MyQueue) Empty() bool {
	return len(q.inStack) == 0 && len(q.outStack) == 0
}

func (q *MyQueue) shiftStacks() {
	if len(q.outStack) != 0 || len(q.inStack) == 0 {
		return
	}
	for len(q.inStack) != 0 {
		move := q.inStack[len(q.inStack)-1]
		q.inStack = q.inStack[:len(q.inStack)-1]
		q.outStack = append(q.outStack, move)
	}
}

func IntSqrt(x int) int {
	if x < 2 {
		return x
	}
	left := 1
	right := x
	ans := 0

	for left <= right {
		mid := left + (right-left)/2
		if mid == x/mid {
			return mid
		} else if mid > x/mid {
			right = mid - 1
		} else {
			ans = mid
			left = mid + 1
		}
	}

	return ans
}

func TestEasy(t *testing.T) {
	fmt.Println(IntSqrt(8))
}

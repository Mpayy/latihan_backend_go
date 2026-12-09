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

func RunningSum(nums []int) []int {
	res := make([]int, len(nums))
	sum := 0
	for i, num := range nums {
		sum += num
		res[i] = sum
	}
	return res
}

func WindowSum(nums []int, k, start int) int {
	if k < 0 || start < 0 {
		return 0
	}
	if k+start > len(nums) {
		k = len(nums) - start
	}
	sum := 0
	for i := range k {
		sum += nums[start+i]
	}
	return sum
}

func WindowSums(nums []int, k int) []int {
	if k <= 0 || k > len(nums) {
		return []int{}
	}

	res := make([]int, 0)
	left := 0
	sum := 0
	for right, num := range nums {
		sum += num
		if right-left+1 == k {
			res = append(res, sum)
			sum -= nums[left]
			left++
		}
	}
	return res
}

func IsAnagram(a, b string) bool {
	charA := make(map[rune]int, 0)

	for _, char := range a {
		charA[char]++
	}

	for _, charB := range b {
		if _, ok := charA[charB]; !ok {
			return false
		}

		if charA[charB] <= 0 {
			return false
		}

		charA[charB]--
	}

	for _, value := range charA {
		if value != 0 {
			return false
		}
	}

	return true
}

func WordCount(words []string) map[string]int {
	res := make(map[string]int, 0)

	for _, word := range words {
		if word != "" {
			res[word]++
		}
	}

	return res
}

func RemoveDuplicates(nums []int) []int {
	res := make([]int, 0)
	if len(nums) == 0 {
		return res
	}
	seen := nums[0]
	res = append(res, nums[0])
	for _, num := range nums {
		if num != seen {
			res = append(res, num)
			seen = num
		}
	}

	return res
}

func RemoveAdjacent(s string) string {
	stack := make([]rune, 0, len(s))

	for _, char := range s {
		if len(stack) > 0 && stack[len(stack)-1] == char {
			stack = stack[:len(stack)-1]
			continue
		}
		stack = append(stack, char)
	}

	return string(stack)
}

type MinStack struct {
	stack []int
	mins  []int
}

func NewMinStack() *MinStack {
	return &MinStack{
		stack: make([]int, 0),
		mins:  make([]int, 0),
	}
}
func (s *MinStack) Push(x int) {
	s.stack = append(s.stack, x)

	if len(s.mins) != 0 {
		min := s.mins[len(s.mins)-1]
		if x < min {
			s.mins = append(s.mins, x)
		} else {
			s.mins = append(s.mins, min)
		}
	} else {
		s.mins = append(s.mins, x)
	}
}
func (s *MinStack) Pop() (int, bool) {
	if len(s.stack) == 0 {
		return 0, false
	}

	out := s.stack[len(s.stack)-1]
	s.stack = s.stack[:len(s.stack)-1]
	s.mins = s.mins[:len(s.mins)-1]
	return out, true
}
func (s *MinStack) Min() (int, bool) {
	if len(s.stack) == 0 {
		return 0, false
	}

	return s.mins[len(s.mins)-1], true
}

func MergeSorted(a, b []int) []int {
	res := make([]int, 0)
	left := 0
	right := 0
	for left < len(a) && right < len(b) {
		if a[left] < b[right] {
			res = append(res, a[left])
			left++
		} else {
			res = append(res, b[right])
			right++
		}
	}

	for left < len(a) {
		res = append(res, a[left])
		left++
	}
	for right < len(b) {
		res = append(res, b[right])
		right++
	}

	return res
}

func FirstBad(n int, isBad func(int) bool) int {
	left := 1
	right := n

	ans := 0
	for left <= right {
		mid := left + (right-left)/2
		if bad := isBad(mid); bad {
			ans = mid
			right = mid - 1
		} else {
			left = mid + 1
		}
	}

	return ans
}

func MaxWindowSum(nums []int, k int) (int, bool) {
	if k <= 0 || k > len(nums) {
		return 0, false
	}

	left := 0
	currSum := 0
	maxSum := 0
	for right, num := range nums {
		currSum += num
		if right+1 >= k {
			if left == 0 || currSum > maxSum {
				maxSum = currSum
			}
			currSum -= nums[left]
			left++
		}
	}

	return maxSum, true
}

func Difference(a, b []int) []int {
	if len(a) == 0 {
		return []int{}
	}

	res := make([]int, 0, len(a)-1)
	mapA := make(map[int]int, 0)

	for _, numA := range a {
		mapA[numA] = 0
	}

	for _, numB := range b {
		if _, ok := mapA[numB]; ok {
			mapA[numB]++
		}
	}

	for key, value := range mapA {
		if value == 0 {
			res = append(res, key)
		}
	}

	return res
}

func searchInsert(nums []int, target int) int {
	if len(nums) == 0 {
		return 0
	}

	left := 0
	right := len(nums) - 1
	for left <= right {
		mid := left + (right-left)/2
		if target <= nums[mid] {
			right = mid - 1
		} else {
			left = mid + 1
		}
	}

	return left
}

func PeakIndex(nums []int) int {
	left := 0
	right := len(nums) - 1
	for left < right {
		mid := left + (right-left)/2
		if nums[mid] > nums[mid+1] {
			right = mid
		} else {
			left = mid + 1
		}
	}
	return left
}

func CountNegatives(nums []int) int {
	left := 0
	right := len(nums) - 1

	for left <= right {
		mid := left + (right-left)/2
		if nums[mid] >= 0 {
			right = mid - 1
		} else {
			left = mid + 1
		}
	}
	return left
}

func ArrangeCoins(n int) int {
	left := 0
	right := n
	ans := 0
	for left <= right {
		mid := left + (right-left)/2
		if mid*(mid+1)/2 <= n {
			ans = mid
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return ans
}

type MaxStack struct {
	stack []int
	max   []int
}

func NewMaxStack() *MaxStack {
	return &MaxStack{
		stack: make([]int, 0),
		max:   make([]int, 0),
	}
}
func (s *MaxStack) Push(x int) {
	s.stack = append(s.stack, x)
	if len(s.max) == 0 {
		s.max = append(s.max, x)
	} else {
		max := s.max[len(s.max)-1]
		if max < x {
			s.max = append(s.max, x)
		} else {
			s.max = append(s.max, max)
		}
	}
}
func (s *MaxStack) Pop() (int, bool) {
	if len(s.stack) == 0 {
		return 0, false
	}

	pop := s.stack[len(s.stack)-1]
	s.stack = s.stack[:len(s.stack)-1]
	s.max = s.max[:len(s.max)-1]
	return pop, true
}
func (s *MaxStack) Max() (int, bool) {
	if len(s.stack) == 0 {
		return 0, false
	}

	max := s.max[len(s.max)-1]
	return max, true
}

func FirstRepeated(nums []int) (int, bool) {
	unique := make(map[int]struct{}, 0)
	for _, num := range nums {
		if _, ok := unique[num]; ok {
			return num, true
		}

		unique[num] = struct{}{}
	}

	return 0, false
}

// func FirstUnique(nums []int) (int, bool) {
// 	for _, num1 := range nums {
// 		var count int
// 		for _, num2 := range nums {
// 			if num1 == num2 {
// 				count++
// 			}
// 		}

// 		if count == 1 {
// 			return num1, true
// 		}
// 	}

//		return 0, false
//	}
func FirstUnique(nums []int) (int, bool) {
	unique := make(map[int]int, len(nums))
	for _, num := range nums {
		unique[num]++
	}

	for _, num := range nums {
		if count := unique[num]; count == 1 {
			return num, true
		}
	}

	return 0, false
}

func TestEasy(t *testing.T) {
	fmt.Println(FirstUnique([]int{1, 2, 2, 1}))
}

// https://leetcode.com/problems/two-sum/

package main

import "fmt"

func TwoSum(nums []int, target int) []int {
	hashMap := make(map[int]int, len(nums))
	var indices []int
	for i := 0; i < len(nums); i++ {
		diff := target - nums[i]
		value, ok := hashMap[diff]
		if ok {
			indices = append(indices, value)
			indices = append(indices, i)
			return indices
		}
		hashMap[nums[i]] = i
	}
	return indices
}

func main() {
	arrayN := []int{2, 7, 11, 15}
	target := 9
	indices := TwoSum(arrayN[:], target)
	fmt.Printf("Index of two values whose sum is %d is : %v", target, indices)
}


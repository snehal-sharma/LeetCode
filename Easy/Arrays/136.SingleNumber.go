// https://leetcode.com/problems/single-number/description/

package main

import "fmt"

func singleNumber(nums []int) int {
	occurrMap := make(map[int]int, len(nums))

	for i := 0; i < len(nums); i++ {
		value, ok := occurrMap[nums[i]]
		if ok {
			value++
			occurrMap[nums[i]] = value
		} else {
			occurrMap[nums[i]] = 1
		}
	}

	for value, occur := range occurrMap {
		if occur == 1 {
			return value
		}
	}
	return 0
}

func main() {
	nums := []int{4, 1, 2, 1, 2}
	fmt.Println("Number with a single Occurrence is : ", singleNumber(nums))
}

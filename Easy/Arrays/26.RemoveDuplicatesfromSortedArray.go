// https://leetcode.com/problems/remove-duplicates-from-sorted-array/submissions/1895483493/

package main

import "fmt"

func removeDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	left := 1
	for i := 1; i < len(nums); i++ {
		if nums[i] != nums[i-1] {
			nums[left] = nums[i]
			left++
		}
	}
	return left
}

func main() {
	nums := []int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}
	unique := removeDuplicates(nums)
	fmt.Println("Total Unique Elements in array", unique)
	nums = nums[:unique]
	fmt.Println("Final array after removing duplicates", nums)

}

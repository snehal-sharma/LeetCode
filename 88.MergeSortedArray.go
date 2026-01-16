/*
https://leetcode.com/problems/merge-sorted-array/
*/

// You can edit this code!
// Click here and start typing.
package main

import "fmt"

func main() {
	nums1 := []int{1, 2, 3, 0, 0, 0}
	nums2 := []int{2, 5, 6}
	nums1 = merge(nums1, 3, nums2, 3)
	fmt.Println(nums1)
}
func merge(nums1 []int, m int, nums2 []int, n int) []int {
	last := m + n - 1

	for m > 0 && n > 0 {
		if nums1[m-1] >= nums2[n-1] {
			nums1[last] = nums1[m-1]
			m--
		} else {
			nums1[last] = nums2[n-1]
			n--
		}
		last--
	}

	for n > 0 {
		nums1[last] = nums2[n-1]
		n--
	}
	return nums1
}

// https://leetcode.com/problems/intersection-of-two-arrays/description/

package main

import "fmt"

func intersection(nums1 []int, nums2 []int) []int {
	var maxSize int
	if len(nums1) > len(nums2) {
		maxSize = len(nums1)
	}
	intersectMap := make(map[int]int, maxSize)
	seenMap := make(map[int]bool, len(nums2))
	var finalSlice []int
	for i := 0; i < len(nums1); i++ {
		value, ok := intersectMap[nums1[i]]
		if ok {
			value++
			intersectMap[nums1[i]] = value
		} else {
			intersectMap[nums1[i]] = 1
		}
	}

	for j := 0; j < len(nums2); j++ {
		_, ok := intersectMap[nums2[j]]
		if ok {
			if !seenMap[nums2[j]] {
				finalSlice = append(finalSlice, nums2[j])
				seenMap[nums2[j]] = true
			}
		}
	}
	return finalSlice
}

func main() {
	nums1 := []int{4, 9, 5}
	nums2 := []int{9, 4, 9, 8, 4}
	fmt.Println("Intersection of two arrays : ", intersection(nums1, nums2))
}

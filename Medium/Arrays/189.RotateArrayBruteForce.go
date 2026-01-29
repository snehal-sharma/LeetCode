package main

import "fmt"

func Rotate(nums []int, k int) {
	for i := 0; i < k; i++ {
		rotate := nums[len(nums)-1]
		for j := len(nums) - 1; j >= 1; j-- {
			nums[j] = nums[j-1]
		}
		nums[0] = rotate
	}
}

func main() {
	array := []int{1, 2, 3, 4, 5, 6, 7}
	k := 3
	fmt.Println("Array before rotation : ", array)
	Rotate(array, k)
	fmt.Println("Array after rotation : ", array)
}

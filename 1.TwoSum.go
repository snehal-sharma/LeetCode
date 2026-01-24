//https://leetcode.com/problems/two-sum/

func twoSum(nums []int, target int) []int {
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

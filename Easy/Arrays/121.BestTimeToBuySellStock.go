// https://leetcode.com/problems/best-time-to-buy-and-sell-stock/description/

package main

import "fmt"

func maxProfit(prices []int) int {
	maxProfit := 0
	min := 0
	for i := 0; i < len(prices); i++ {
		if prices[min] > prices[i] {
			min = i
		}
		currentProfit := prices[i] - prices[min]
		if currentProfit > maxProfit {
			maxProfit = currentProfit
		}
	}
	return maxProfit
}

func main() {
	nums := []int{7, 1, 5, 3, 6, 4}
	fmt.Println("Maximum Profit : ", maxProfit(nums))
}

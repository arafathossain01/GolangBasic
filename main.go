package main

import "fmt"

func towSum(nums []int, target int) []int {
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				return []int{i, j}
			}
		}
	}
	return []int{}
}

func main() {
	var size, target int
	fmt.Scan(&size)
	fmt.Scan(&target)

	nums := make([]int, size)

	for i := 0; i < size; i++ {
		fmt.Scan(&nums[i])
	}

	result := towSum(nums, target)

	fmt.Println(result)
}

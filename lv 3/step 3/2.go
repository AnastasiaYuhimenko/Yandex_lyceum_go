package main

func Join(nums1, nums2 []int) []int {
	newNums := make([]int, 0, len(nums1)+len(nums2))
	newNums = append(newNums, nums1...)
	newNums = append(newNums, nums2...)
	return newNums
}

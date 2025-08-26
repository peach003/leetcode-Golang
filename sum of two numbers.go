package main

import "fmt"

/*Brute Force

func twoSumBruteForce(nums []int, target int) []int {
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				return []int{i, j}
			}
		}
	}
	return nil
}*/

func twoSumHashMap(nums []int, target int) []int {
	hashmap := make(map[int]int) // key: number, value: index
	for i, num := range nums {
		complement := target - num
		if idx, found := hashmap[complement]; found {
			return []int{idx, i}
		}
		hashmap[num] = i
	}
	return nil
}

var nums = []int{2, 7, 11, 15}
var target = 9

func main() {
	result := twoSumHashMap(nums, target)
	fmt.Println(result)
}

// ================= Go Language Notes =================
//
// 1. Go for loop syntax
//    - Classic for loop (like C/Java):
//         for i := 0; i < len(nums); i++ {
//             // loop body
//         }
//    - For-each style (like Python enumerate):
//         for index, value := range nums {
//             // index and value
//         }
//    - While-like style:
//         for condition {
//             // loop body
//         }
//
// -------------------------------------------------------
//
// 2. nil in Go
//    - nil is the "zero value" for reference types in Go
//    - Applies to: pointers, slices, maps, interfaces, channels, func types
//    - Similar to Python's None
//    - Example in Two Sum:
//         return nil // means "no result"
//    - Difference:
//         var a []int = nil   // no slice allocated
//         b := []int{}        // empty slice allocated
//         a == nil → true
//         b == nil → false
//
// -------------------------------------------------------
//
// 3. Go vs Python syntax comparison (common in coding problems)
//
//    | Feature             | Python                          | Go
//    |---------------------|---------------------------------|-----------------------------|
//    | Define array        | nums = [2, 7, 11, 15]           | nums := []int{2, 7, 11, 15} |
//    | Length              | len(nums)                       | len(nums)                   |
//    | Loop index+value    | for i, num in enumerate(nums):  | for i, num := range nums {  |
//    | Loop only value     | for num in nums:                | for _, num := range nums {  |
//    | Dict / Hashmap      | hashmap = {}                    | hashmap := make(map[int]int)|
//    | Key exists check    | if key in hashmap:              | if val, ok := hashmap[key]; ok { |
//    | Get dict value      | val = hashmap[key]              | val := hashmap[key]         |
//    | Add dict entry      | hashmap[key] = value            | hashmap[key] = value        |
//    | Function def        | def two_sum(nums, target):      | func twoSum(nums []int, target int) []int { |
//    | Return multiple     | return a, b                     | return a, b                 |
//    | Null / None         | None                            | nil                         |
//    | For loop count      | for i in range(n):              | for i := 0; i < n; i++ {}   |
//    | While loop          | while condition:                | for condition {}            |
//
// =======================================================

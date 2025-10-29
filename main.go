package main

import "fmt"

func main() {
	a := []int{5, 1, 2, 5}
	b := []int{4, 2, 5, 1, 1, 2}

	uniqueA := getUnique(a)
	uniqueB := getUnique(b)
	fmt.Println(uniqueA, uniqueB)

	common := getCommon(a, b)
	fmt.Println(common)

	allUnique := getAllUnique(a, b)
	fmt.Println(allUnique)
}

func getUnique(arr []int) []int {
	seen := make(map[int]bool)
	result := []int{}

	for _, num := range arr {
		if !seen[num] {
			seen[num] = true
			result = append(result, num)
		}
	}
	return result
}
func getCommon(a, b []int) []int {
	set := make(map[int]bool)
	result := []int{}

	for _, num := range a {
		set[num] = true
	}

	for _, num := range b {
		if set[num] {
			result = append(result, num)
			set[num] = false
		}
	}
	return result
}

func getAllUnique(a, b []int) []int {
	all := make(map[int]bool)

	for _, num := range a {
		all[num] = true
	}

	for _, num := range b {
		all[num] = true
	}

	result := []int{}
	for num := range all {
		result = append(result, num)
	}
	return result
}

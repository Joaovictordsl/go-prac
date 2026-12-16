package main

import "fmt"

func findMaxConsecutiveOnes(nums []int) int {

	// [1,1,0,1,1,1] → 3
	// [1,1,0,1]     → 2
	// [0,0]         → 0

	record := 0
	counter := 0
	for _, one := range nums {
		if one == 1 {
			counter++

		} else {
			counter = 0
		}
		if counter > record {
			record = counter
		}

	}

	return record
}

func reverseString(s []byte) {

	// "hello" → "olleh"
	// "abcd"  → "dcba"

	left := 0
	right := len(s) - 1

	for left < right {
		s[left], s[right] = s[right], s[left]
		left++
		right--
	}

}

func runningSum(nums []int) []int {

	// [1,2,3,4] → [1,3,6,10]
	// [3,-1,2]  → [3,2,4]

	acc := 0
	arr := []int{}
	for _, val := range nums {
		acc += val
		arr = append(arr, acc)
	}

	return arr
}

func maximumWealth(accounts [][]int) int {

	// [[1,5],[7,3],[3,5]]       → 10
	// [[2,8,7],[7,1,3],[1,9,5]] → 17

	richest := 0

	for _, account := range accounts {
		acc := 0
		for _, balance := range account {
			acc += balance
		}
		if acc > richest {
			richest = acc
		}
	}

	return richest
}

func getConcatenation(nums []int) []int {
	// [1,2,1] → [1,2,1,1,2,1]
	res := make([]int, 0, 2*len(nums))
	res = append(res, nums...)
	res = append(res, nums...)

	return res
}

func main() {

	arr := []int{1, 2, 3, 1, 1, 1, 1, 1, 1, 2, 2, 1, 1}

	fmt.Println(findMaxConsecutiveOnes(arr))

	reverse := []byte("Hello")

	reverseString(reverse)
	fmt.Println(string(reverse))

	runSum := []int{1, 2, 3, 4}
	fmt.Println(runningSum(runSum))

	accounts := [][]int{{1, 2, 3, 4, 100}, {4, 5, 6}, {1, 2}, {10, 6}, {25}}

	fmt.Println(maximumWealth(accounts))

	concat := []int{1, 1, 2, 2, 2}
	fmt.Println(getConcatenation(concat))

}

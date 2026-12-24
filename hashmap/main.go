package main

import (
	"fmt"
)

func containsDuplicate(nums []int) bool {

	seen := map[int]bool{}

	for _, num := range nums {
		if seen[num] {
			return true
		}

		seen[num] = true

	}

	return false
}

func isAnagram(s string, t string) bool {

	if len(s) != len(t) {
		return false
	}

	count := make(map[rune]int)

	for _, letter := range s {
		count[letter]++
	}

	for _, letter := range t {
		if count[letter] == 0 {
			return false
		}
		count[letter]--
	}
	return true
}

func twoSum(nums []int, target int) []int {

	pos := make(map[int]int)

	for key, val := range nums {
		pos[val] = key
	}

	for i, n := range nums {
		rest := target - n
		j, ok := pos[rest]

		if ok && j != i {
			return []int{i, j}
		}
	}

	return nil
}

func groupAnagrams(strs []string) [][]string {

	count := map[string][]string{}

	fmt.Println(count)

	return [][]string{}
}
func main() {

	//arr := []int{1, 2, 3, 4, 1}

	//fmt.Println(containsDuplicate(arr))
	//fmt.Println(containsDuplicate([]int{}))

	// fmt.Println(isAnagram("roma", "amor")) // true
	// fmt.Println(isAnagram("rato", "gato")) // false
	// fmt.Println(isAnagram("aab", "abb"))   // false: mesmas letras, quantidades diferentes
	// fmt.Println(isAnagram("ana", "anaa"))  // false: tamanhos diferentes
	// fmt.Println(twoSum([]int{2, 7, 11, 15}, 9)) // [0 1]
	// fmt.Println(twoSum([]int{4, 2, 7}, 9))      // [1 2]
	// fmt.Println(twoSum([]int{3, 2, 4}, 6))      // [1 2]
	// fmt.Println(twoSum([]int{3, 3}, 6))         // [0 1]
	groupAnagrams([]string{""})
	//fmt.Println(groupAnagrams([]string{"roma", "pato", "amor", "topa", "mora"}))
	// [[roma amor mora] [pato topa]]  (a ordem pode variar)
	//fmt.Println(groupAnagrams([]string{""}))  // [[]]
	//fmt.Println(groupAnagrams([]string{"a"})) // [[a]]
}

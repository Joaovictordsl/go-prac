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

func main() {

	arr := []int{1, 2, 3, 4, 1}

	fmt.Println(containsDuplicate(arr))
	fmt.Println(containsDuplicate([]int{}))

	fmt.Println(isAnagram("roma", "amor")) // true
	fmt.Println(isAnagram("rato", "gato")) // false
	fmt.Println(isAnagram("aab", "abb"))   // false: mesmas letras, quantidades diferentes
	fmt.Println(isAnagram("ana", "anaa"))  // false: tamanhos diferentes

}

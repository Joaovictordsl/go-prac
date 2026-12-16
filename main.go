package main

import "fmt"

func getConcatenation(nums []int) []int {
	result := []int{}

	for _, val := range nums {
		result = append(result, val)
	}

	for _, val := range result {
		result = append(result, val)
	}

	return result
}

func main() {

	arr := []int{1, 1, 2, 3, 4}
	arr2 := []int{15, 15, 22, 22}
	fmt.Println(getConcatenation(arr))  // esperado: 10
	fmt.Println(getConcatenation(arr2)) // esperado: 20

}

package main

import "fmt"

func Sum(numbers []int) int {
	var ans int
	for i := 0; i < len(numbers); i++ {
		ans += numbers[i]
	}
	return ans
}

func main() {

	numbers := []int{1, 2, 3, 4, 5}

	fmt.Println(Sum(numbers))
}

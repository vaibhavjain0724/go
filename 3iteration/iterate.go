package main

import "fmt"

func repeat(char string, num int) string {
	var ans string
	for i := 0; i < num; i++ {
		ans = ans + char
	}
	return ans
}

func main() {
	fmt.Println(repeat("a", 5))
}

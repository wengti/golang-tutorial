package main

import "fmt"

func main() {
	fmt.Println("Sum:", sumNumbers(1, 2, 3, 4, 5))
}

func sumNumbers(numbers ...int) int {
	result := 0
	for _, value := range numbers {
		result += value
	}
	return result
}

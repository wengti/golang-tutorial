package main

import "fmt"

func main() {
	age := 32
	fmt.Printf("Current Age: %d\n", age)
	editToAdultAge(&age)
	fmt.Printf("Adult Age: %d\n", age)

}

// Advantage of pointer
// 1. No need copy value to a new address when passing to a func
// 2. Can directly mutate the value in a func
func editToAdultAge(age *int) {
	*age = *age - 18
}

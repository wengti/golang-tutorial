
# Functions

1. Passing functions as a parameter
```go
package main

import "fmt"

func main() {
	numbers := []int{1, 2, 3}

	doubled := transformNumbers(&numbers, doubleTransformation)
	fmt.Println("Doubled:", doubled)
}

func transformNumbers(numbers *[]int, transformFunc func(int) int) []int {
	transformed := make([]int, len(*numbers))
	for idx, number := range *numbers {
		transformed[idx] = transformFunc(number)
	}
	return transformed
}

func doubleTransformation(number int) int {
	return number * 2
}

```

2. Returning function value in a function
``` go
package main

import "fmt"

func main() {
	numbers := []int{0, 2, 3}
	transformation := functionSelector(&numbers)

	doubled := transformNumbers(&numbers, transformation)
	fmt.Println("Original:", numbers)
	fmt.Println("Result:", doubled)
}

func transformNumbers(numbers *[]int, transformFunc func(int) int) []int {
	transformed := make([]int, len(*numbers))
	for idx, number := range *numbers {
		transformed[idx] = transformFunc(number)
	}
	return transformed
}

func doubleTransformation(number int) int {
	return number * 2
}

func tripleTransformation(number int) int {
	return number * 3
}

func functionSelector(numbers *[]int) func(int) int {
	if (*numbers)[0] == 1 {
		return doubleTransformation
	} else {
		return tripleTransformation
	}
}

```

3. Annonymous Function - Define a function when its needed as a parameter
```go
package main

import "fmt"

func main() {
	numbers := []int{0, 2, 3}

	doubled := transformNumbers(&numbers, func(n int) int {
		return n * 2
	})
	fmt.Println("Original:", numbers)
	fmt.Println("Result:", doubled)
}

func transformNumbers(numbers *[]int, transformFunc func(int) int) []int {
	transformed := make([]int, len(*numbers))
	for idx, number := range *numbers {
		transformed[idx] = transformFunc(number)
	}
	return transformed
}
```

4. Closure Function - Basically same as Annonymous Function, but is defined when needed to be returned
```go
package main

import "fmt"

func main() {
	numbers := []int{0, 2, 3}

	doubled := transformNumbers(&numbers, functionSelector(&numbers))
	fmt.Println("Original:", numbers)
	fmt.Println("Result:", doubled)
}

func transformNumbers(numbers *[]int, transformFunc func(int) int) []int {
	transformed := make([]int, len(*numbers))
	for idx, number := range *numbers {
		transformed[idx] = transformFunc(number)
	}
	return transformed
}

func functionSelector(numbers *[]int) func(int) int {
	if (*numbers)[0] == 1 {
		return func(n int) int {
			return n * 2
		}
	} else {
		return func(n int) int {
			return n * 3
		}
	}
}

```

5. Factorial - Calling the same function internally
```go
package main

import "fmt"

func main() {
	fmt.Println("Factorial:", factorial(5))
}

func factorial(number int) int {
	if number == 0 {
		return 1
	}
	return number * factorial(number-1)
}

```

6. Variadic Function - pass a series of values to a function without forming arrays / slices
```go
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

```
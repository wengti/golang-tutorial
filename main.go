package main

import (
	"fmt"
)

func greet(text string) {
	fmt.Println(text)
}

func endingGreet(text string) {
	fmt.Println(text)
}

func main() {
	greet("Hi")
	defer endingGreet("Bye bye!")
	defer endingGreet("Bye bye bye!")
	defer endingGreet("Bye bye bye bye!")
	greet("You though this is the end?")

}

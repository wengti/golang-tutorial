package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"example.com/6.0-go-struct-practice/note"
)

var scanner = bufio.NewScanner(os.Stdin)

func main() {
	title := getUserInput("Note Title")
	content := getUserInput("Note Content")

	note, noteError := note.New(title, content)
	if noteError != nil {
		fmt.Println(noteError)
	}

	note.Display()
	note.WriteToFile()
	fmt.Println("The note has been saved successfully.")
}

func getUserInput(prompt string) string {
	fmt.Printf("%s: ", prompt)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

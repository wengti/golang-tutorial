package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"example.com/6.0-go-struct-practice/note"
	"example.com/6.0-go-struct-practice/todo"
)

var scanner = bufio.NewScanner(os.Stdin)

type saver interface {
	Save() error
}

type displayer interface {
	Display()
}

type outputtable interface {
	displayer
	saver
}

func main() {
	// Note
	title := getUserInput("Note Title")
	content := getUserInput("Note Content")
	userNote, noteError := note.New(title, content)
	if noteError != nil {
		fmt.Println(noteError)
	}

	noteSaveError := displayAndSave(userNote)
	if noteSaveError != nil {
		fmt.Println(noteSaveError)
	}

	// Todo
	todo_content := getUserInput("Todo Content")
	userTodo, todoError := todo.New(todo_content)
	if todoError != nil {
		fmt.Println(todoError)
	}

	todoSaveError := displayAndSave(userTodo)
	if todoSaveError != nil {
		fmt.Println(todoSaveError)
	}

	a := 1
	b := 2
	showType(a)
	showTypeTwo(a)
	fmt.Printf("%v\n", add(a, b))

}

func getUserInput(prompt string) string {
	fmt.Printf("%s: ", prompt)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func displayAndSave(data outputtable) error {
	data.Display()

	saveError := data.Save()
	if saveError != nil {
		return saveError
	}

	fmt.Println("The data has been saved successfully.")
	return nil
}

func showType(a any) {
	switch a.(type) {
	case string:
		fmt.Printf("String: %v\n", a)
	case int:
		fmt.Printf("Integer: %d\n", a)
	case float64:
		fmt.Printf("Float64: %.2f\n", a)
	default:
		fmt.Println("Unknown Type.")
	}
}

func showTypeTwo(a any) {
	strA, ok := a.(string)
	if ok {
		fmt.Printf("String: %v\n", strA)
		return
	}

	intA, ok := a.(int)
	if ok {
		fmt.Printf("Integer: %v\n", intA)
		return
	}

	floatA, ok := a.(float64)
	if ok {
		fmt.Printf("Float64: %.2f\n", floatA)
		return
	}

	fmt.Println("Unknown Type.")
}

func add[T string | float64 | int](a, b T) T {
	return a + b
}

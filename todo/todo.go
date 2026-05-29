package todo

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type Todo struct {
	Content string `json:"content"`
}

func (t *Todo) Display() {
	fmt.Printf("Todo\n")
	fmt.Printf("Content:\n%s\n\n", t.Content)
}

func (t *Todo) Save() error {
	fileName := "todo"
	jsonData, jsonErr := json.Marshal(t)
	if jsonErr != nil {
		return jsonErr
	}

	writeError := os.WriteFile(fileName+".json", jsonData, 0644)
	return writeError
}

func New(inputContent string) (*Todo, error) {
	if inputContent == "" {
		return &Todo{}, errors.New("Input title and content cannot be empty.")
	}

	return &Todo{
		Content: inputContent,
	}, nil
}

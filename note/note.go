package note

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type Note struct {
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func (n *Note) Display() {
	fmt.Printf("Title of the Note: %s\n\n", n.Title)
	fmt.Printf("Content:\n%s\n\n", n.Content)
}

func (n *Note) WriteToFile() error {
	fileName := strings.ReplaceAll(strings.ToLower(n.Title), " ", "_")
	jsonData, jsonErr := json.Marshal(n)
	if jsonErr != nil {
		return jsonErr
	}

	writeError := os.WriteFile(fileName+".json", jsonData, 0644)
	return writeError
}

func New(inputTitle, inputContent string) (Note, error) {
	if inputTitle == "" || inputContent == "" {
		return Note{}, errors.New("Input title and content cannot be empty.")
	}

	return Note{
		Title:     inputTitle,
		Content:   inputContent,
		CreatedAt: time.Now(),
	}, nil
}

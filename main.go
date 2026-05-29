package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"example.com/5.0-go-struct/user"
)

var scanner = bufio.NewScanner(os.Stdin)

func main() {

	userFirstName := getInput("First Name")
	userLastName := getInput("Last Name")
	userBirthdate := getInput("Birthdate (DD/MM/YYYY)")

	normalUser, userError := user.New(userFirstName, userLastName, userBirthdate)
	if userError != nil {
		fmt.Println(userError)
	}

	normalUser.ShowInfo()
	normalUser.ClearName()
	normalUser.ShowInfo()

	admin, adminError := user.NewAdmin(userFirstName, userLastName, userBirthdate)
	if adminError != nil {
		fmt.Println(adminError)
	}

	admin.ShowInfo()
	admin.ClearName()
	admin.ShowInfo()

}

func getInput(inputText string) string {
	fmt.Printf("%s: ", inputText)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())

}

package main

xxxxxxxxx

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

const balanceFileName string = "balance.txt"

func readBalanceFromFile() (float64, error) {
	// Read data from the file ([]byte)
	data, err := os.ReadFile(balanceFileName)
	if err != nil {
		return 0, errors.New("Error: Fail to read the balance file.")
	}

	// Parse to string then to float
	balanceVal, parseErr := strconv.ParseFloat(string(data), 64)
	if parseErr != nil {
		return balanceVal, errors.New("Error: Fail to parse the read value into float64.")
	}

	// Return the read balance value
	return balanceVal, nil
}

func writeBalanceToFile(inputVal float64, depositMode bool) (float64, error) {
	// Get the current balance value
	balanceVal, readErr := readBalanceFromFile()
	if readErr != nil {
		return balanceVal, errors.New(readErr.Error())
	}

	// Sanitize the input value, must be greater than 0
	if inputVal <= 0 {
		return balanceVal, errors.New("Error: Invalid Input Value. It must be greater than 0.")
	}

	// Deposit (+) / Withdrawal (-)
	var newBalanceVal float64 = 0
	if depositMode {
		newBalanceVal = balanceVal + inputVal
	} else {
		// Sanitize the value to make sure only withdraw as much as available
		if inputVal > balanceVal {
			var errorMsg string = fmt.Sprintf("Error: You tried to withdraw more than the balance, which is %.2f", balanceVal)
			return balanceVal, errors.New(errorMsg)
		}
		newBalanceVal = balanceVal - inputVal
	}

	// Write new balance to the file
	newBalanceValStr := fmt.Sprintf("%f", newBalanceVal)
	err := os.WriteFile(balanceFileName, []byte(newBalanceValStr), 0644)
	if err != nil {
		return balanceVal, errors.New("Error: Fail to write new balance value to the file.")
	}

	// Return new balance value
	return newBalanceVal, nil
}

func main() {

	var choice int

	for {
		fmt.Println("")
		fmt.Println("Welcome to Go Bank!")
		fmt.Println("What would you like to do today? ")
		fmt.Println("1. View Balance")
		fmt.Println("2. Deposit Money")
		fmt.Println("3. Withdraw Money")
		fmt.Println("4. Exit")

		fmt.Print("Please enter your choice (1-4): ")
		fmt.Scan(&choice)

		if choice == 1 {
			balanceVal, err := readBalanceFromFile()
			if err != nil {
				fmt.Println(err)
				continue
			}
			fmt.Printf("Your balance: %.2f\n", balanceVal)
		} else if choice == 2 {
			var depositVal float64 = 0
			fmt.Print("Enter the deposit amount: ")
			fmt.Scan(&depositVal)

			newBalanceVal, err := writeBalanceToFile(depositVal, true)
			if err != nil {
				fmt.Println(err)
			}

			fmt.Printf("New Balance: %.2f\n", newBalanceVal)
		} else if choice == 3 {
			var withdrawalVal float64 = 0
			fmt.Print("Enter the withdrawal amount: ")
			fmt.Scan(&withdrawalVal)

			newBalanceVal, err := writeBalanceToFile(withdrawalVal, false)
			if err != nil {
				fmt.Println(err)
			}

			fmt.Printf("New Balance: %.2f\n", newBalanceVal)
		} else {
			fmt.Println("Thanks for visiting us. Please come back soon!")
			break
		}
	}
}

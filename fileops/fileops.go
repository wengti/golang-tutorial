package fileops

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func ReadBalanceFromFile(fileName string) (float64, error) {
	// Read data from the file ([]byte)
	data, err := os.ReadFile(fileName)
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

func WriteBalanceToFile(fileName string, inputVal float64, depositMode bool) (float64, error) {
	// Get the current balance value
	balanceVal, readErr := ReadBalanceFromFile(fileName)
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
	err := os.WriteFile(fileName, []byte(newBalanceValStr), 0644)
	if err != nil {
		return balanceVal, errors.New("Error: Fail to write new balance value to the file.")
	}

	// Return new balance value
	return newBalanceVal, nil
}

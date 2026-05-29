package main

import (
	"fmt"

	"example.com/go-mod/fileops"
)

const balanceFileName string = "balance.txt"

func main() {

	var choice int

	for {
		presentOptions()

		fmt.Print("Please enter your choice (1-4): ")
		fmt.Scan(&choice)

		if choice == 1 {
			balanceVal, err := fileops.ReadBalanceFromFile(balanceFileName)
			if err != nil {
				fmt.Println(err)
				continue
			}
			fmt.Printf("Your balance: %.2f\n", balanceVal)
		} else if choice == 2 {
			var depositVal float64 = 0
			fmt.Print("Enter the deposit amount: ")
			fmt.Scan(&depositVal)

			newBalanceVal, err := fileops.WriteBalanceToFile(balanceFileName, depositVal, true)
			if err != nil {
				fmt.Println(err)
			}

			fmt.Printf("New Balance: %.2f\n", newBalanceVal)
		} else if choice == 3 {
			var withdrawalVal float64 = 0
			fmt.Print("Enter the withdrawal amount: ")
			fmt.Scan(&withdrawalVal)

			newBalanceVal, err := fileops.WriteBalanceToFile(balanceFileName, withdrawalVal, false)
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

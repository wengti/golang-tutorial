package main

import (
	"fmt"

	"11.0-tax-calculator/filemanager"
	"11.0-tax-calculator/prices"
)

func main() {

	// Can use either one of the file manager

	// userFileManager, userFileManagerError := filemanager.New("user_prices.txt", "calculated_prices.json")
	userFileManager, userFileManagerError := filemanager.NewCmdManager()

	if userFileManagerError != nil {
		fmt.Println(userFileManagerError)
		return
	}

	taxJobs, taxJobsError := prices.NewTaxIncludedPricesJob(&userFileManager)
	if taxJobsError != nil {
		fmt.Println(taxJobsError)
		return
	}
	taxJobs.Process()

}

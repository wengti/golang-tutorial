package main

import "fmt"

func main() {
	var revenue float64
	var expenses float64
	var taxRate float64

	getUserInput("Revenue", &revenue)
	getUserInput("Expenses", &expenses)
	getUserInput("Tax Rate", &taxRate)

	ebt, profit := calcVals(revenue, expenses, taxRate)

	fmt.Printf("EBT: %.2f | Profit: %.2f", ebt, profit)

}

func getUserInput(text string, variable *float64) {
	fmt.Printf("%s: ", text)
	fmt.Scan(variable)
}

func calcVals(revenue, expenses, taxRate float64) (float64, float64) {
	ebt := revenue - expenses
	profit := ebt * (100 - taxRate) / 100
	return ebt, profit
}

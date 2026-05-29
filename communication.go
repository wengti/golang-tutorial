package main

import (
	"fmt"

	"github.com/Pallinder/go-randomdata"
)

func presentOptions() {

	fmt.Println("")
	fmt.Println("Welcome to Go Bank!")
	fmt.Printf("Contact us 24/7 at %s.\n", randomdata.PhoneNumber())
	fmt.Println("What would you like to do today? ")
	fmt.Println("1. View Balance")
	fmt.Println("2. Deposit Money")
	fmt.Println("3. Withdraw Money")
	fmt.Println("4. Exit")
}

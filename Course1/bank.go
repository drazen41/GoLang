package main

import (
	"fmt"

	"example.com/bank/fileops"
	"github.com/Pallinder/go-randomdata"
)

const accountBalanceFile = "balance.txt"

func bank() {

	var accountBalance, err = fileops.GetFloatFromFile(accountBalanceFile)
	/* if err != nil {
		fmt.Println("Error")
		fmt.Println(err)
		fmt.Println("-------------------------")
		panic("Can't continue, sorry.")
	} */
	if err != nil {
		fmt.Println("Error")
		fmt.Println(err)
		fmt.Println("-------------------------")
	}

	fmt.Println("Welcome to Bank")
	fmt.Println("Reach us 24/7", randomdata.PhoneNumber())

	for i := 0; i < 200; i++ {

		presentOptions()

		var choice int
		fmt.Print("Enter your choice: ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			fmt.Printf("Your account balance is: %.2f\n", accountBalance)
		case 2:
			var depositAmount float64
			fmt.Print("Enter amount to deposit: ")
			fmt.Scan(&depositAmount)
			if depositAmount <= 0 {
				fmt.Println("Deposit amount must be greater than zero")
				continue
			}
			accountBalance += depositAmount
			fileops.WriteFloatToFile(accountBalance, accountBalanceFile)
			fmt.Printf("Your new account balance is: %.2f\n", accountBalance)
		case 3:
			var withdrawAmount float64
			fmt.Print("Enter amount to withdraw: ")
			fmt.Scan(&withdrawAmount)
			if withdrawAmount <= accountBalance {
				accountBalance -= withdrawAmount
				fileops.WriteFloatToFile(accountBalance, accountBalanceFile)
				fmt.Printf("Your new account balance is: %.2f\n", accountBalance)
			} else {
				fmt.Println("Insufficient funds")
			}
		default:
			fmt.Println(("Goodbye"))
			return
		}

		//wantsCheckBalance := choice == 1
		/* if choice == 1 {
			fmt.Printf("Your account balance is: %.2f\n", accountBalance)
		} else if choice == 2 {
			var depositAmount float64
			fmt.Print("Enter amount to deposit: ")
			fmt.Scan(&depositAmount)
			if depositAmount <= 0 {
				fmt.Println("Deposit amount must be greater than zero")
				continue
			}
			accountBalance += depositAmount
			fmt.Printf("Your new account balance is: %.2f\n", accountBalance)
		} else if choice == 3 {
			var withdrawAmount float64
			fmt.Print("Enter amount to withdraw: ")
			fmt.Scan(&withdrawAmount)
			if withdrawAmount <= accountBalance {
				accountBalance -= withdrawAmount
				fmt.Printf("Your new account balance is: %.2f\n", accountBalance)
			} else {
				fmt.Println("Insufficient funds")
			}
		} else {
			//fmt.Println("Thank you for using our bank. Goodbye!")
			break
		} */

	}

	fmt.Println("Thans for choosing our bank.")

}

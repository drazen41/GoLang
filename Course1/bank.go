package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

func writeBalanceToFile(balance float64) {
	balanceText := fmt.Sprint(balance)
	os.WriteFile(accountBalanceFile, []byte(balanceText), 0644)
}

const accountBalanceFile = "balance.txt"

func getBalanceFromFile() (float64, error) {
	data, err := os.ReadFile(accountBalanceFile)
	if err != nil {
		return 1000, errors.New("Failed to find balance file.")
	}
	balanceText := string(data)
	balance, err := strconv.ParseFloat(balanceText, 64)
	if err != nil {
		return 1000, errors.New("Failed to parse stored balance value.")
	}
	return balance, nil
}
func bank() {

	var accountBalance, err = getBalanceFromFile()
	if err != nil {
		fmt.Println("Error")
		fmt.Println(err)
		fmt.Println("-------------------------")
		panic("Can't continue, sorry.")
	}
	fmt.Println("Welcome to Bank")

	for i := 0; i < 200; i++ {

		fmt.Println("What do you want to do?")
		fmt.Println("1. Check balance")
		fmt.Println("2. Deposit money")
		fmt.Println("3. Withdraw money")
		fmt.Println("4. Exit")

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
			writeBalanceToFile(accountBalance)
			fmt.Printf("Your new account balance is: %.2f\n", accountBalance)
		case 3:
			var withdrawAmount float64
			fmt.Print("Enter amount to withdraw: ")
			fmt.Scan(&withdrawAmount)
			if withdrawAmount <= accountBalance {
				accountBalance -= withdrawAmount
				writeBalanceToFile(accountBalance)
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

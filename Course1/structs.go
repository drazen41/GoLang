package main

import (
	"fmt"

	"example.com/bank/user"
)

type str string

func (text str) log() {
	fmt.Println(text)
}

func structs() {
	firstName := getUserData("Enter your first name: ")
	lastName := getUserData("Enter your last name: ")
	birthDate := getUserData("Enter your birth date: ")
	var log str = "Logging user data..."
	log.log()
	var appUser *user.User
	/* user = User{
		FirstName: firstName,
		LastName:  lastName,
		BirthDate: birthDate,
		CreatedAt: time.Now(),
	} */

	appUser, err := user.New(firstName, lastName, birthDate)
	if err != nil {
		fmt.Println("Error creating user:", err)
		return
	}

	//fmt.Printf("Hello, %s %s! You were born on %s.\n", user.FirstName, user.LastName, user.BirthDate)
	//fmt.Printf("User created at: %s\n", user.CreatedAt)
	//outputUserData(&user)
	appUser.OutputUserData()
	//user.ClearUserName()
	//user.OutputUserData()

	adminEmail := getUserData("Enter admin email: ")
	adminPassword := getUserData("Enter admin password: ")

	admin, err := user.NewAdmin(adminEmail, adminPassword, *appUser)
	if err != nil {
		fmt.Println("Error creating admin:", err)
		return
	}
	fmt.Printf("Admin created with email: %s and associated user: %s %s\n", admin.Email, admin.User.FirstName, admin.User.LastName)

}
func outputUserData(user *user.User) {
	// (*user).FirstName = "John"
	// (*user).LastName = "Doe"
	// (*user).BirthDate = "1990-01-01"
	// (*user).CreatedAt = time.Now()
	fmt.Printf("Hello, %s %s! You were born on %s.\n", user.FirstName, user.LastName, user.BirthDate)
	fmt.Printf("User created at: %s\n", user.CreatedAt)
}

func getUserData(promptText string) string {
	fmt.Print(promptText)
	var value string
	fmt.Scanln(&value)
	return value
}

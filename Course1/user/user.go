package user

import (
	"fmt"
	"time"
)

type User struct {
	FirstName string
	LastName  string
	BirthDate string
	CreatedAt time.Time
}
type Admin struct {
	Email    string
	Password string
	User     User
}

func (user User) OutputUserData() {
	fmt.Printf("Hello, %s %s! You were born on %s.\n", user.FirstName, user.LastName, user.BirthDate)
	fmt.Printf("User created at: %s\n", user.CreatedAt)
}
func (user *User) ClearUserName() {
	(*user).FirstName = ""
	user.LastName = ""
}
func (user *User) New(firstName, lastName, birthDate string) (*User, error) {
	if firstName == "" || lastName == "" || birthDate == "" {
		fmt.Println("Error: All fields are required.")
		return nil, fmt.Errorf("all fields are required")
	}
	return &User{
		FirstName: firstName,
		LastName:  lastName,
		BirthDate: birthDate,
		CreatedAt: time.Now(),
	}, nil
}
func (tip *User) NewAdmin(email, password string, user User) (*Admin, error) {
	if email == "" || password == "" {
		fmt.Println("Error: Email and password are required.")
		return nil, fmt.Errorf("email and password are required")
	}
	return &Admin{
		Email:    email,
		Password: password,
		User:     user,
	}, nil
}

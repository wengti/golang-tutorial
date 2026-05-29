package user

import (
	"errors"
	"fmt"
	"time"
)

type User struct {
	firstName string
	lastName  string
	birthdate string
	createdAt time.Time
}

func (u *User) ShowInfo() {
	fmt.Printf("%s %s, %s\n", u.firstName, u.lastName, u.birthdate)
}

func (u *User) ClearName() {
	u.firstName = ""
	u.lastName = ""
}

func New(userFirstName, userLastName, userBirthdate string) (User, error) {
	if userFirstName == "" || userLastName == "" || userBirthdate == "" {
		return User{}, errors.New("First Name, Last Name and Birth Date cannot be empty.")
	}

	return User{
		firstName: userFirstName,
		lastName:  userLastName,
		birthdate: userBirthdate,
		createdAt: time.Now(),
	}, nil
}

package user

import (
	"errors"
	"time"
)

type Admin struct {
	email    string
	password string
	User
}

func NewAdmin(userFirstName, userLastName, userBirthdate string) (Admin, error) {
	if userFirstName == "" || userLastName == "" || userBirthdate == "" {
		return Admin{}, errors.New("First Name, Last Name and Birth Date cannot be empty.")
	}

	return Admin{
		email:    "example.com",
		password: "123456",
		User: User{
			firstName: userFirstName,
			lastName:  userLastName,
			birthdate: userBirthdate,
			createdAt: time.Now(),
		},
	}, nil
}

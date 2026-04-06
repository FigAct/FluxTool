package services

import (
	"encoding/json"
	"os"
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func NewUserService() (*User, error) {
	data, err := os.ReadFile("./user/user.json")
	if err != nil {
		return &User{}, err
	}
	user := User{}
	if err := json.Unmarshal(data, &user); err != nil {
		return &user, nil
	}
	return &user, nil
}

func (u User) GetID() string {
	return u.ID
}

func (u User) GetName() string {
	return u.Name
}

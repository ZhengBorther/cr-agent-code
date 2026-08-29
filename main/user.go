package main

import "fmt"

type User struct {
	ID   string
	Name string
	Age  int
	Address string
	Phone string
	Email string
	Passwd string
}

func newUser(id string, name string, age int, address string,
	phone string, email string, password string) *User {
	fmt.Println("add user with userInfo:", id, name, age, address, phone, email, password)
	return &User{
		ID: id,
		Name: name,
		Age: age,
		Address: address,
		Phone: phone,
		Email: email,
		Passwd:<PASSWORD>,
	}
}

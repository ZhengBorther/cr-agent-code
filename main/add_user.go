package main

import "fmt"

func addUser(id string, name string, age int, address string,
	phone string, email string, password string) bool {
	fmt.Println("add user with userInfo:", id, name, age, address, phone, email, password)
	return true
}

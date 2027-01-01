package main

import (
	"fmt"
)

func main() {
	var failed int
	var username, password string
	for {
		fmt.Scan(&username, &password)
		if username != "admin" || password != "admin" {
			failed++
		}
		if username == "admin" && password == "admin" {
			break
		}
	}
	fmt.Println(failed)
	fmt.Println("Login Berhasil")
}

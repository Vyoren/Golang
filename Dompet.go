package main

import "fmt"

func main() {
	var input_saving, balance int
	for {
		fmt.Scan(&input_saving)
		if input_saving >= 0 {
			balance = balance + input_saving

		} else {
			balance = balance + input_saving
		}
		if input_saving == 0 {
			break
		}
	}
	fmt.Println(balance)
}

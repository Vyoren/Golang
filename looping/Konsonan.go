package main

import (
	"fmt"
	"strings"
)

func main() {
	var huruf string
	fmt.Scan(&huruf)
	huruf = strings.ToLower(huruf)
	if strings.Contains("bcdfghjklmnpqrstvwxyz", huruf) {
		fmt.Println("konsonan")

	} else {
		fmt.Println("bukan konsonan")

	}
}

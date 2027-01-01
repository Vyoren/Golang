package main

import "fmt"

func main() {
	var orang int
	fmt.Scan(&orang)
	if orang%7 == 0 {
		orang = orang / 7
	} else if orang%7 != 0 {
		orang = orang/7 + 1

	}
	fmt.Println(orang)
}

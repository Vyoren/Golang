package main

import "fmt"

func main() {
	var diskon, uang float64
	var ikut_CLO bool
	fmt.Scan(&uang, &ikut_CLO)
	diskon = uang * 0.35
	if ikut_CLO {
		uang = uang - diskon
		fmt.Print("potongan 35%, maka: ")

	} else {
		fmt.Print("tidak diskon 35%, maka: ")
	}
	fmt.Println(uang, "Rp")
}

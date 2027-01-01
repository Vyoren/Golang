package main

import "fmt"

func main() {
	var tarif, bayaran, jarak int
	tarif = 10000
	fmt.Scan(&jarak)
	if jarak > 5 {
		bayaran = tarif + 4000
	} else {
		bayaran = tarif
	}
	fmt.Println(bayaran)
}

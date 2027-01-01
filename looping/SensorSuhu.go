package main

import "fmt"

func main() {
	var suhu int
	jumlah := 0
	total := 0

	for {
		fmt.Scan(&suhu)

		if suhu > 35 {
			break
		}

		jumlah++
		total += suhu
	}

	rata := 0

	if jumlah > 0 {
		rata = total / jumlah
	}

	fmt.Println(jumlah, rata)
}

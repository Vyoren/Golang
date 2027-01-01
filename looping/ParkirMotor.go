package main

import "fmt"

func main() {
	var biaya int
	jumlah := 0
	total := 0
	bonus := 0

	for {
		fmt.Scan(&biaya)

		if biaya == -1 {
			break
		}

		jumlah++
		total += biaya
	}

	if total > 50000 {
		bonus = 10000
	}

	uangPetugas := total + bonus

	fmt.Println(jumlah, total, uangPetugas)
}

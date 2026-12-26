package main

import "fmt"

func main() {
	var i, n, bayar, hasil int
	fmt.Scan(&n)

	for i = 1; i <= n; i++ {
		fmt.Scan(&bayar)

		if bayar >= 500000 {
			bayar = bayar - 50000
		}
		hasil = hasil + bayar
	}

	fmt.Println("total keseluruhan setelah diskon:", hasil)
}

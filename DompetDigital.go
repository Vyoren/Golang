package main

import "fmt"

func main() {
	var rendang, bayar int
	fmt.Scan(&bayar)
	rendang = 50000
	if bayar >= rendang {
		fmt.Println("pembayaran berhasil")
	} else {
		fmt.Println("pembayaran tidak berhasil")
	}
}

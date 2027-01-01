package main

import "fmt"

func main() {
	var i, a, b, hasil int

	fmt.Scan(&a, &b)
	for i = a + (1 - (a % 2)); i <= b; i += 2 {
		hasil = hasil + i
		fmt.Print(i, " ")
	}
	fmt.Println(hasil)

}

// untuk kode ini, masih ada yang gua ragukan pengertian dari for loop nya.

package main

import "fmt"

func main() {
	var PilihanMenu int
	fmt.Scan(&PilihanMenu)
	switch PilihanMenu {
	case 1:
		fmt.Println("Air Mineral - Rp 4.000")
	case 2:
		fmt.Println("Teh Botol - Rp 6.000")
	case 3:
		fmt.Println("Kopi Susu - Rp 10.000")
	default:
		fmt.Println("Menu Tidak Tersedia")
	}
}

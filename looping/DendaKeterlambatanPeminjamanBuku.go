package main

import "fmt"

func main() {
	var denda, hari, terlambat, total_denda_awal, total_denda_akhir int
	fmt.Scan(&hari)
	total_denda_awal = 10000
	terlambat = 5000
	if hari <= 5 {
		denda = total_denda_awal
	}
	if hari > 5 {
		denda = total_denda_awal + terlambat
	}
	total_denda_akhir = denda
	fmt.Println(total_denda_akhir)

}

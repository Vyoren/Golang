package main

import "fmt"

func main() {
	var panjang, luas_alas, tinggi, volume, luas_permukaan float64

	fmt.Scan(&panjang, &luas_alas, &tinggi)
	volume = luas_alas * tinggi
	total_volume := volume * panjang
	luas_permukaan = 2 * ((panjang * luas_alas) + (panjang * tinggi) + (luas_alas * tinggi))
	fmt.Println(total_volume, luas_permukaan)

}

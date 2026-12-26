package main

import (
	"fmt"
)

func main() {
	var i, n int
	var nilai, hasil bool
	nilai = true //Dihapus: tidak masalah. fmt.Scan(&nilai)
	//===========//akan langsung mengisi nilai Boolean dari input.
	//===========//Dipertahankan: juga tidak masalah. Nilai nilai
	//===========// akan ditimpa ketika fmt.Scan() membaca input pertama.

	hasil = true //Jangan dihapus. Ini penting karena hasil merupakan
	//===========//accumulator AND dan harus dimulai dari true.
	fmt.Scan(&n)
	for i = 1; i <= n; i++ {
		fmt.Scan(&nilai)
		hasil = hasil && nilai

	}
	fmt.Println(hasil)
}

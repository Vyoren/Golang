package main

import (
	"fmt"
	"math"
)

func main() {
	var i, n, massa, volume, hasil int
	var rata_rata float64
	fmt.Scan(&n)
	for i = 1; i <= n; i++ {
		fmt.Scan(&massa, &volume)
		hasil = hasil + massa*volume
	}
	rata_rata = float64(hasil) / float64(n)
	rata_rata = math.Round(rata_rata*100) / 100

	fmt.Printf("%g\n", rata_rata)

}

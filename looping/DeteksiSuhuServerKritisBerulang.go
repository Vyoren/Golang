package main

import "fmt"

func main() {
	var n, i, counter int
	var celcius float64
	fmt.Scan(&n)
	for i = 1; i <= n; i++ {
		fmt.Scan(&celcius)
		if celcius >= 85.0 {
			counter++
		}
	}
	fmt.Println("Total peringatan suhu tinggi:", counter)
}

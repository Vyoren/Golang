package main

import "fmt"

func main() {
	var n, i, tambah, kurang, reset, Z int
	var kode string
	fmt.Scan(&n)
	for i = 1; i <= n; i++ {
		if kode == "" {
			fmt.Scan(&kode)
			print("input kosong")

		} else {
			switch kode {
			case "A":
				tambah++
			case "B":
				kurang++
			case "C":
				reset++
			default:
				fmt.Print(Z)
			}
		}

	}
	fmt.Print("%d", tambah, "%d", kurang, "%d", reset)
}

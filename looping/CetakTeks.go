package main

import "fmt"

func main() {
	var n, m int

	// Membaca dua bilangan bulat positif: n dan m
	if _, err := fmt.Scan(&n, &m); err != nil {
		return
	}

	// Validasi sederhana sesuai syarat soal (bilangan bulat positif dan n < m)
	if n <= 0 || m <= 0 || n >= m {
		fmt.Println("Masukan harus memenuhi n > 0, m > 0, dan n < m")
		return
	}

	// Mencetak barisan dari n ke m
	for i := n; i <= m; i++ {
		if i > n {
			fmt.Print(" ")
		}
		fmt.Print(i)
	}
	fmt.Println()
}

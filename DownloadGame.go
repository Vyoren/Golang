package main

import "fmt"

func main() {
	var ukuran, kecepatan int
	menit := 0
	total := 0

	fmt.Scan(&ukuran)

	for total < ukuran {
		fmt.Scan(&kecepatan)

		menit++
		total += kecepatan
	}

	fmt.Println(menit, total)
}

package main

import "fmt"

func main() {
	var nilai, hadir float64
	fmt.Scan(&nilai, &hadir)
	switch {
	case nilai >= 85 && hadir >= 80:
		fmt.Println("Sangat Memuaskan")
	case nilai >= 70 && hadir >= 75:
		fmt.Println("Memuaskan")
	case nilai >= 55 && hadir >= 75:
		fmt.Println("Cukup")
	default:
		fmt.Println("Tidak Lulus")

	}
}

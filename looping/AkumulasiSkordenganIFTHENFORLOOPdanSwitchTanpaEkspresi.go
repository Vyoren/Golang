package main

import "fmt"

func main() {
	var skorRonde int
	totalPoin := 0

	for i := 1; i <= 5; i++ {
		fmt.Scan(&skorRonde)

		if skorRonde < 0 {
			fmt.Println("Skor minus diabaikan")
		} else {
			totalPoin += skorRonde
		}
	}

	status := ""

	switch {
	case totalPoin >= 300:
		status = "Sangat Baik"
	case totalPoin >= 150:
		status = "Cukup Baik"
	default:
		status = "Perlu Latihan"
	}

	fmt.Printf("Total Poin: %d | Status: %s\n", totalPoin, status)
}

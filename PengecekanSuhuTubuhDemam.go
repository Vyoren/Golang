package main

import "fmt"

func main() {
	var celcius float64
	fmt.Scan(&celcius)
	if celcius >= 37.5 {
		fmt.Println("Suhu tinggi, Anda terdeteksi demam")

	} else if celcius <= 37.5 {
		fmt.Println("Suhu rendah, Anda terdeteksi sehat")
	}
}

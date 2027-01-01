package main

import "fmt"

func main() {
	var gol1, gol2, gol3, gol4, tertinggi, terendah int
	fmt.Scan(&gol1, &gol2, &gol3, &gol4)
	tertinggi = gol1
	terendah = gol1
	if gol2 > tertinggi {
		tertinggi = gol2
	}
	if gol3 > tertinggi {
		tertinggi = gol3
	}
	if gol4 > tertinggi {
		tertinggi = gol4

	}
	if gol2 < terendah {
		terendah = gol2
	}
	if gol3 < terendah {
		terendah = gol3
	}
	if gol4 < terendah {
		terendah = gol4

	}
	fmt.Println(tertinggi, terendah)

}

package main

import "fmt"

func main() {
	var n, i, level, jam_bermain, pemain_elit int
	fmt.Scan(&n)
	for i = 1; i <= n; i++ {
		fmt.Scan(&level, &jam_bermain)
		if level >= 50 && jam_bermain > 40 {
			pemain_elit++
		}
	}
	fmt.Println("Total pemain berpredikat Elite:", pemain_elit)
}

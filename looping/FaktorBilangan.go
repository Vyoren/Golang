package main

import "fmt"

func main() {
	var d, N int
	var s bool

	fmt.Scan(&N)
	for d = 1; d <= N; d++ {
		s = N%d == 0
		fmt.Println(d, s)
	}
}

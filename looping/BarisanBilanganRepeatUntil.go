package main

import "fmt"

func main() {
	var i, n int
	fmt.Scan(&n)
	i = 0
	for {
		i = i + 1
		fmt.Print(" ", i)
		if i == n {
			break
		}
	}
}

package main

import "fmt"

func main() {
	var n, m, x, y, bahan int
	fmt.Scan(&n, &m, &x, &y)
	for x <= n && y <= m {
		n = n - x
		m = m - y
		bahan++
	}
	fmt.Print(bahan)
}

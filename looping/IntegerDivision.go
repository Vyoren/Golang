package main

import "fmt"

func main() {
	var x, y, i, xi int
	fmt.Scan(&x, &y)
	i = 0
	xi = x
	for xi >= y {
		xi = xi - y
		i = i + 1
	}
	fmt.Println(x, "%", y, "=", xi)
	fmt.Println(x, "/", y, "=", i)

}

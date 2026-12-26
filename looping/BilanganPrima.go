package main

import "fmt"

func main() {
	var n, i int
	var prima bool
	fmt.Scan(&n)
	prima = true
	for i = 2; i < n; i++ {
		if n%i == 0 {
			prima = false
		}
	}
	if prima == true {
		fmt.Println("prima")
	} else if prima == false {
		fmt.Println("bukan prima")
	}
}

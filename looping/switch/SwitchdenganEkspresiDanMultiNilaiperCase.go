package main

import (
	"fmt"
	"strings"
)

func main() {
	var Hari string
	fmt.Scan(&Hari)
	Hari = strings.ToUpper(Hari)
	switch Hari {
	case "SEN", "SEL", "RAB", "KAM", "JUM":
		fmt.Println("hari kerja")
	case "SAB", "MIN":
		fmt.Println("hari libur")
	default:
		fmt.Println("bukan hari")
	}

}

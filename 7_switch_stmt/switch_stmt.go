package main

import (
	"fmt"
	"time"
)

func main() {
	//somple switch
	i := 3
	switch i {
	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("two")
	case 3:
		fmt.Println("three")
	default:
		fmt.Println("other")
	}

	fmt.Println("------------multiple condition switch")
	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("its weekend")
	default:
		fmt.Println("its workday")
	}

	//type switch  interface anytye value
	whoAmI := func(i interface{}) {
		switch t := i.(type) {
		case int:
			fmt.Println("Its an integer")
		case string:
			fmt.Println("Its an istring")
		case bool:
			fmt.Println("Its an boolean")
		default:
			fmt.Println("other", t)
		}
	}
	//whoAmI("bhakti")
	//whoAmI(45.9s)
	whoAmI(5453)
}

package main

import "fmt"

func main() {
	first := true
	min := 0
	a := map[int]string{1: "Bhakti", 2: "Sakshi", 3: "Samruddhi", -8: "Sharvari"}
	for key := range a {
		if first || key < min {
			min = key
			first = false
		}
	}
	fmt.Println("Minimum key", min)
}

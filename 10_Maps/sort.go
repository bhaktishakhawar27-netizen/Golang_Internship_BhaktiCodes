package main

import (
	"fmt"
	"sort"
)

func main() {
	num := map[int]string{1111: "bhakti", 21: "sakshi", 32: "guru", 344: "bhaktu"}
	no := []int{} //slice

	//loop
	for key := range num {
		no = append(no, key)

	}
	sort.Ints(no)

	//loop
	for _, key := range no {
		fmt.Println(key, num[key])
	}
}

package main

import (
	"fmt"
	"sort"
)

func main() {

	marks := map[string]int{
		"Rahul": 80,
		"Priya": 95,
		"Amit":  70,
		"Sneha": 85,
	}

	names := []string{}

	for name := range marks {
		names = append(names, name)
	}

	sort.Slice(names, func(i, j int) bool {
		return marks[names[i]] < marks[names[j]]
	})

	fmt.Println("Marks in Ascending Order:")

	for _, name := range names {
		fmt.Println(name, ":", marks[name])
	}
}

package main

import "fmt"

func main() {
	// for
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}

	fmt.Println()
	//while
	j := 1
	for j <= 10 {
		fmt.Print(j, "\t")
		j++
	}
	fmt.Println()
}

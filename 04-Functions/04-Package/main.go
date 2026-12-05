package main

import (
	"fmt"
	"example.com/mathlib"
)
var (
	a = 10
	b = 20
)

func main() {
	p := 40
	q := 50

	add(p, q) // for run: go run main.go add.go

	fmt.Println("This part came from another package")
	mathlib.Add(30,20)
}

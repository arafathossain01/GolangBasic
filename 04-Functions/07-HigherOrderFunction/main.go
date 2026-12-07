package main

import "fmt"

func processOperation(a int, b int, op func(x int, y int)) { // op func(x int, y int) --> callback function
	op(a, b)
}

func add(x int, y int) {
	sum := x + y
	fmt.Println("Sum is:", sum)
}

func call() func(a int, b int, c int) {
	return add2 // function return
}

func add2(a int, b int, c int) {
	sum := a + b + c
	fmt.Println("Sum is:", sum)
}
func main() {
	processOperation(10, 20, add)
	sum := call()
	sum(1, 2, 3)
}

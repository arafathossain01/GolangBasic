package functionexpression

import "fmt"

var Mul = func(a int, b int) {
	z := a * b
	fmt.Println("Multiplication from function expression: ", z)
}

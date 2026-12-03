package main

import (
	"fmt"

	"function.com/01-BasicFunction"
	"function.com/02-FunctionExpression"
)

func init() {
	fmt.Println("===Init Function===")
	fmt.Println("This is init function, user can't call this function.")
}
func main() {
	fmt.Println("===Standard Function===")
	basicfunction.Add(10, 20)

	fmt.Println("===Returned Function===")
	retFunc := basicfunction.Add2(30, 40)
	fmt.Println("Returned Function: ", retFunc)

	fmt.Println("===Another Returned Function===")
	retFunc2, retFunc3 := basicfunction.Sub(20, 30)
	fmt.Println("Returned Function: ", retFunc2, retFunc3)

	fmt.Println("===Function Expression===")
	functionexpression.Mul(30, 40)

}

package main

import "fmt"

// func a() {
// 	i := 0

// 	fmt.Println("First ", i)
// 	defer fmt.Println("Second ", i)
// 	i++
// 	defer fmt.Println("Fourth ", i)
// 	fmt.Println("Third ", i)

// 	return
// }

// named return values
func calculator() (result int) {
	fmt.Println("First ", result)

	defer func() {
		result = result + 10
		fmt.Println("defer ", result)
	}()

	result = 5
	fmt.Println("Second", result)
	return
}

// func calc() int {
// 	result := 0
// 	fmt.Println("First", result)

// 	defer func() {
// 		result = result + 10
// 		fmt.Println("defer ", result)
// 	}()

// 	result = 5
// 	fmt.Println("second ", result)

// 	return result
// }

func calc() (result int) {
	fmt.Println("first ", result)

	show := func() {
		result = result + 10
		fmt.Println("defer ", result)
	}
	defer show()
	result = 5
	p := func(a int) {
		fmt.Println("ami ", a)
	}

	defer p(result)

	defer fmt.Println(result)

	fmt.Println("Second ", result)
	defer fmt.Println(5)
	return
}

func main() {
	// a()
	// re := sum(10,20)

	// a := calculator()
	// fmt.Println(a)

	b := calc()
	fmt.Println(b)
}
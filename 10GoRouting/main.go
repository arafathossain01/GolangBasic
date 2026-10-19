package main

import (
	"fmt"
	"time"
)

func print(num int){
	fmt.Println("Hello Arafat", num)
}
func main(){
	go print(1)
	go print(2)
	go print(3)
	go print(4)
	go print(5)
	
	time.Sleep(2 * time.Second)	
}
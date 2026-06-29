package main

import "fmt"

var a = 20
var b = 30

func add (x int, y int){
	z:= x+y
	fmt.Println(z)
} 

func main(){
	 p := 30
	q := 40
	x :=18
	add(p,q)
	add(a,b)
	add(p,a)

	if x>=18{
		z :=10
		fmt.Println("hello")
		fmt.Println(z)
	}
	fmt.Println(Good Bye)
	
}
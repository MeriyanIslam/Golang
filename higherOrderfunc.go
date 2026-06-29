package main

import "fmt"

func processOperation(a int, b int , op func(x int, y int)){ //Higher Order Function
	op(a,b)

}
func add (x int , y int){ //first order function 
	z:= x+y

	fmt.Println(z)
}

func call() func(q int,z int){
	return sum
}

func sum(e,r int){
	s:= e+r

	fmt.Println(s)
}

func main(){
	processOperation(2,5 , add)
	
	add:= call()

	add(5,7)
}
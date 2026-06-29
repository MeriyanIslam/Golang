package main

import "fmt"

const a =10

var p = 34

func outer() func(){

	money:=30

	age:= 45

	fmt.Println("Age", age)

//escape Analysis 
	show:= func(){
		money = money +a +p
		fmt.Println(money)
	}

	return show
}

func call(){
	incr1:= outer()

	incr1()
	incr1()

	incr2 := outer()

	incr2()
	incr2()
}



func init(){
	fmt.Println("Hello")

}

func main(){
	call()
}
package main

import "fmt"
var(
	c= 10
	d =23
)
func PrintNUm(num int){
	fmt.Println(num)
}



func main(){
	Numbers(c,d)
}
func Numbers(a int, b int){
	add:= a+ b
	PrintNUm(add)
}
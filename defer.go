package main 

import "fmt"

func a (){
	i :=2
	fmt.Println(i)
	defer fmt.Println(i)

	i = i +1 
	fmt.Println(i)
	return
}

func b (){
	for c:=0; c<4; c++{
		fmt.Println(c)
	}
}

func main(){
	a()
	b()
}
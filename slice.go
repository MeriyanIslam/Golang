package main

import "fmt"


func chenageslice(a []int)[]int{
	a [0] = 10
	a = append(a,11)
	return a
}
func main(){
	// arr := [6] string{"This","is","a", "go","interview","Question"}
	// fmt.Println(arr)

	// s:= arr[0:4]
	// fmt.Println(s)

	// s1:= s[1:3]
	// fmt.Println(s1)
	// fmt.Println(len(arr))
	// fmt.Println(cap(s))
	// fmt.Println(len(s))


	// nums:=[] int{1,2,4,8} //slice literal
	// fmt.Println(len(nums), cap(nums),nums)
	// r:= make([]int, 3)

	// fmt.Println(r)


	// var x []int  //empty slice or nil sliec
	// x = append(x, 1 ,6 , 4,5,66)
	// y := x
	// y = append(y ,3)
	// x = append(x ,23)
	

	// x[0]= 7
	// fmt.Println(x)
	// fmt.Println(y)
	

	x:= [] int {1,2,3,4,5,6}

	x = append(x,8)
	x = append(x,9)

	a:= x[4:]

	y := chenageslice(a)

	fmt.Println(x)
	fmt.Println(y)
}
package main

import "fmt"

func main() {
	var array [10]int   
	k := 0
	num := 1

	for i := 0; i < 2; i++ {       
		for j := 0; j < 10; j++ {   
			if num%2 == 0 {       
				array[k] = num
				k++
			}
			num++
		}
	}

	fmt.Println(array)
}
package main

import "fmt"

func mrv()(int,int){
	return 1, 2
}
func main(){
	a, b := mrv()
	fmt.Println(a, b)
	_, c := mrv()
	fmt.Println(c)
}
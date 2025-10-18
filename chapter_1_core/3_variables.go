package main

import "fmt"

func main(){
	var a = 10
	fmt.Println(a)
	fmt.Println("type of a is", fmt.Sprintf("%T", a))
	var b int = 20
	fmt.Println(b)
	fmt.Println("type of b is", fmt.Sprintf("%T", b))
	name := "amansatyawani"
	fmt.Println(name)
	fmt.Println("type of name is", fmt.Sprintf("%T", name))
}

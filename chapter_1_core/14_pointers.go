package main

import (
	"fmt"
)
func val(ival int){
	ival=10
}
func ptr(p *int){
	*p=0
}
func main(){
	i:=10
	fmt.Println(i)
	val(i)
	fmt.Println(i)
	ptr(&i)
	fmt.Println(i)
}

package main

import "fmt"
type person struct{
		name string
		age int
	}
func newPerson(name string, age int) *person{
	p:=person{name, age}
	return &p
}
func main(){
	fmt.Println(person{"Aman", 25})
	fmt.Println(newPerson("Aman", 25))
	fmt.Println(&person{"Aman", 25})	
}
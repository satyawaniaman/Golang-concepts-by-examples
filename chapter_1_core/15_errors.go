package main

import (
	"errors"
	"fmt"
)
func double(a int)(int, error){
	if a<0{
		return -1, errors.New("a cannot be negative")
	}
	return a+a, nil
}
func checkStr(s string) error{
	if s==""{
		return fmt.Errorf("%w: string cannot be empty", errors.New("error"))
	}
	return nil
}
func main(){
	i:=-10
	fmt.Println(i)
	fmt.Println(double(i))
	err:=checkStr("")
	if err!= nil{
		fmt.Println(err)
	}
}
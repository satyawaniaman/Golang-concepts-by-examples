package main

import (
	"fmt"
)
func main(){
	s := make([]string, 1)
	fmt.Println("emp:", s, "len:", len(s), "cap:", cap(s))
	s = append(s, "dice")
	fmt.Println("emp:", s, "len:", len(s), "cap:", cap(s))
	l := s[:2]
	fmt.Println("l:", l)
}
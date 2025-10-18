package main

import (
	"fmt"
)
func main(){
	m:= make(map[string]int)
	m["a"] = 100
	m["b"] = 200
	fmt.Println(m, "len:", len(m))
}

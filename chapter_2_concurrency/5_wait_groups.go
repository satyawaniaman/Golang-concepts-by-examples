package main

import (
	"fmt"
	"sync"
	"time"
) 
func work(id int){
	fmt.Printf("worker %d starting\n", id)
	time.Sleep(time.Second)
	fmt.Printf("worker %d done\n", id)
}
func main(){
	var wg sync.WaitGroup

	for i:=1;i<=5;i++{
		wg.Go(func(){
			work(i)
		})
	}
	wg.Wait()
}







// Note: if a WaitGroup is explicitly passed into functions, it should be done by pointer.
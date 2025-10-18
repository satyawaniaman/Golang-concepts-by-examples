package main

import (
	"fmt"
	"sync"
)
type Container struct{
	mu sync.Mutex
	counter map[string]int
}
func (c *Container) inc(name string){
	c.mu.Lock()
	defer c.mu.Unlock()
	c.counter[name]++
}
func main(){
	c := Container{
		counter: map[string]int{"a": 0},
	}
	var wg sync.WaitGroup
	work:= func(name string, n int){
		for range n{
			c.inc(name)
		}
	}
	wg.Go(func(){
		work("a", 100)
	})
	wg.Go(func(){
		work("a", 100)
	})
	wg.Wait()
	fmt.Println(c.counter)
}







// Note that mutexes must not be copied, so if this struct is passed around, it should be done by pointer.
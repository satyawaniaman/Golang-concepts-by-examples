package main

import (
	"bufio"
	"fmt"
	"os"
)

func check(e error) {
    if e != nil {
        panic(e)
    }
}

func main() {
    // Create a test file with some content first
    f, err := os.Create("test.txt")
    check(err)
    
    // Write initial content
    _, err = f.WriteString("hello world\nthis is a test file\n")
    check(err)
    f.Close()

    // Reading
    f, err = os.Open("test.txt")
    check(err)
    
    r4 := bufio.NewReader(f)
    b4, err := r4.Peek(5)
    check(err)
    fmt.Printf("5 bytes: %s\n", string(b4))

    f.Close()

    // Writing
    f, err = os.OpenFile("test.txt", os.O_APPEND|os.O_WRONLY, 0644)
    check(err)
    
    w := bufio.NewWriter(f)
    n4, err := w.WriteString("buffered\n")
    check(err)
    fmt.Printf("wrote %d bytes\n", n4)

    w.Flush()
    f.Close()
    
    // Clean up
    err = os.Remove("test.txt")
    check(err)
}
package main

import "fmt"

func helloWorld() string {
	return "Hello from Go!"
}

func main() {
	fmt.Println("Hello, World!")
	fmt.Println(helloWorld())
}

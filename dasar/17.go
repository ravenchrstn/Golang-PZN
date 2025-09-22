package main

import "fmt"

func main() {

	switch length := 10; length > 5 {
	case true:
		fmt.Println("kurang dari 5")
	case false:
		fmt.Println("lebih dari 5")
	}
}

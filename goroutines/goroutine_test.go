package goroutines

import (
	"fmt"
	"testing"
)

func DisplayNumber(number int) {
	fmt.Println("Number", number)
}

func RunHelloWorld() {
	fmt.Println("Hello World!")
}

func TestCreateGoroutine(t *testing.T) {
	// go RunHelloWorld()
	for i := 0; i < 100000; i++ {
		go DisplayNumber(i)
	}
	// fmt.Println("aku duluan")
	// time.Sleep(5 * time.Second)
}

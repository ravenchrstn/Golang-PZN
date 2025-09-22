package channel

import (
	"fmt"
	"testing"
	"time"
)

// berfokus untuk menandai function yang menerima channel melalui parameter untuk menerima atau mengirim data saja

func OnlyIn(channel chan<- string) {
	// time.Sleep(time.Second * 2)
	channel <- "Ouro Kroni"
}

func OnlyOut(channel <-chan string) {
	fmt.Println(<-channel)
}

func TestInOutChannel(t *testing.T) {
	channel := make(chan string)
	go OnlyIn(channel)
	// fmt.Println("test")
	go OnlyOut(channel)
	// fmt.Println("test a")
	time.Sleep(time.Second * 2)

	defer close(channel)
}

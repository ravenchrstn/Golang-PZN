package channel

import (
	"fmt"
	"testing"
)

func TestCreateChannel(t *testing.T) {
	channel := make(chan string)
	// fmt.Println(<-channel)
	defer close(channel)

	go func() {
		// time.Sleep(2 * time.Second)
		channel <- "Anya Forger"
		fmt.Println("fungsi dalam channel selesai")
	}()

	data := <-channel
	fmt.Println("data:", data)

	// time.Sleep(time.Second * 5)
}

func GiveMeResponse(channel chan string) {
	// time.Sleep(time.Second * 2)
	channel <- "Anya Forger"
}

func TestChannelAsParameter(t *testing.T) {
	channel := make(chan string)
	defer close(channel)

	go GiveMeResponse(channel)
	// data := <-channel
	fmt.Println(<-channel)

	// fmt.Printf("%T\n", channel)
}

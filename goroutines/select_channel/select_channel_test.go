package select_channel

import (
	"fmt"
	"testing"
	"time"
)

func GiveMeResponse(channel chan<- string, word string) {
	channel <- word
}

func TestSelectChannel(t *testing.T) {
	counter := 0
	channel1 := make(chan string)
	channel2 := make(chan string)

	go GiveMeResponse(channel1, "Anya Forger")
	go GiveMeResponse(channel2, "Void Forger")

	for {
		select {
		case data := <-channel1:
			fmt.Println("Data dari channel1:", data)
			counter++
		case data := <-channel2:
			fmt.Println("Data dari channel2:", data)
			counter++
		}

		if counter == 1 {
			break
		}
	}

	time.Sleep(time.Second * 10)

	defer close(channel1)
	defer close(channel2)
}

func TestDefaultSelectChannel(t *testing.T) {
	counter := 0
	channel1 := make(chan string)
	channel2 := make(chan string)

	go GiveMeResponse(channel1, "Anya Forger")
	go GiveMeResponse(channel2, "Void Forger")

	for {
		select {
		case data := <-channel1:
			fmt.Println("Data dari channel1:", data)
			counter++
		case data := <-channel2:
			fmt.Println("Data dari channel2:", data)
			counter++
		default:
			fmt.Println("menunggu data")
		}

		if counter == 2 {
			break
		}
	}

	defer close(channel1)
	defer close(channel2)
}

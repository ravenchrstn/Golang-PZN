package buffered_channel

import (
	"fmt"
	"testing"
)

func TestBufferedChannel(t *testing.T) {
	channel := make(chan string, 3)
	channel <- "Anya"
	channel <- "Raven"
	channel <- "Void"

	fmt.Println(<-channel)
	fmt.Println(<-channel)
	fmt.Println(<-channel)

	defer close(channel)
}

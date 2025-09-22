package range_channel

import (
	"fmt"
	"strconv"
	"testing"
)

func TestRangeChannel(t *testing.T) {
	channel := make(chan string, 1)

	go func() {
		for i := 0; i < 5; i++ {
			channel <- "Data ke-" + strconv.Itoa(i)
		}
		close(channel)
	}()

	for data := range channel {
		fmt.Println("Menerima data:", data)
	}

	fmt.Println("Done")
}

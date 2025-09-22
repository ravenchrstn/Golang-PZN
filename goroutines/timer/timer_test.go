package timer

import (
	"fmt"
	"testing"
	"time"
)

func TestTimer(t *testing.T) {
	timer := time.NewTimer(5 * time.Second)

	fmt.Println(5 * time.Second)
	time := <-timer.C
	fmt.Println(time)
}

func TestTicker(t *testing.T) {
	ticker := time.NewTicker(1 * time.Second)

	for tick := range ticker.C {
		fmt.Println(tick)
	}
}

func TestTick(t *testing.T) {
	tick := time.Tick(1 * time.Second)

	for tick := range tick {
		fmt.Println(tick)
	}
}

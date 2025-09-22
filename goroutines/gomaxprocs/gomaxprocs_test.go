package gomaxprocs

import (
	"fmt"
	"runtime"
	"testing"
)

func TestGomaxprocs(t *testing.T) {
	totalCPU := runtime.NumCPU()
	fmt.Println("CPU:", totalCPU)

	totalThread := runtime.GOMAXPROCS(-1)
	fmt.Println("Thread:", totalThread)

	totalGO := runtime.NumGoroutine()
	fmt.Println("Goroutine:", totalGO)
}

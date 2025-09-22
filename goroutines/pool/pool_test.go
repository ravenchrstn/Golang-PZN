package pool

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestPool(t *testing.T) {
	pool := sync.Pool{
		New: func() interface{} {
			return "New"
		},
	}

	pool.Put("Void")
	pool.Put("Forger")
	pool.Put("Anya")

	for i := 0; i < 10; i++ {
		go func() {
			data := pool.Get()
			fmt.Println(data)
			// time.Sleep(time.Second * 1)
			// pool.Put(data)
		}()
	}

	time.Sleep(2 * time.Second)
}

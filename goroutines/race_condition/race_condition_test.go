package race_condition

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestRaceCondition(t *testing.T) {
	x := 0

	for i := 1; i <= 1000; i++ {
		go func() {
			for j := 1; j <= 100; j++ {
				x++
			}
		}()
	}

	// time.Sleep(time.Second * 5)
	fmt.Println(x)
}

func TestMutex(t *testing.T) {
	x := 0
	var mutex sync.Mutex

	for i := 1; i <= 1000; i++ {
		go func() {
			for j := 1; j <= 100; j++ {
				mutex.Lock()
				x++
				mutex.Unlock()
			}
		}()
	}

	// time.Sleep(time.Second * 5)
	fmt.Println(x)
}

type BankAccount struct {
	mutex   sync.RWMutex
	balance int
}

func (account *BankAccount) AddBalance(amount int) {
	account.mutex.Lock()
	account.balance += amount
	account.mutex.Unlock()
}

func (account *BankAccount) GetBalance() int {
	account.mutex.RLock()
	balance := account.balance
	account.mutex.RUnlock()
	return balance
}

func TestReadWriteMutex(t *testing.T) {
	account := BankAccount{}

	for i := 1; i <= 100; i++ {
		go func() {
			for j := 1; j <= 100; j++ {
				account.AddBalance(1)
				fmt.Println("Current Balance:", account.GetBalance())
			}
		}()
	}

	time.Sleep(time.Second * 5)
	fmt.Println("Final Balance:", account.GetBalance())
}

package generic

import (
	"fmt"
	"testing"
)

type Data[T any] struct {
	First  T
	Second T
}

func TestData(t *testing.T) {
	data := Data[string]{
		First:  "Anya",
		Second: "Forger",
	}

	fmt.Println(data)
}

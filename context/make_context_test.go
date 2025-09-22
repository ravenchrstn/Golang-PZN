package context

import (
	"context"
	"fmt"
	"testing"
)

func TestMakeContext(t *testing.T) {
	background := context.Background()
	fmt.Println(background)

	todo := context.TODO()
	fmt.Println(todo)
}

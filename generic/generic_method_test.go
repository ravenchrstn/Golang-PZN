package generic

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func (d *Data[_]) SayHello(name string) string {
	return "Hello " + name
}

func (d *Data[T]) ChangeFirst(first T) T {
	d.First = first
	return first
}

func TestGenericMethod(t *testing.T) {
	data := Data[string]{
		First:  "Raven",
		Second: "Christian",
	}

	assert.Equal(t, "Anya", data.ChangeFirst("Anya"))
	assert.Equal(t, "Hello Raven", data.SayHello("Raven"))
}

package generic

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type GetterSetter[T any] interface {
	GetValue() T
	SetValue(value T)
}

type Teacher[T any] struct {
	Name T
}

func (teacher *Teacher[T]) GetValue() T {
	return teacher.Name
}

func (teacher *Teacher[T]) SetValue(value T) {
	teacher.Name = value
}

func ChangeValue[T any](param GetterSetter[T], value T) T {
	param.SetValue(value)
	return param.GetValue()
}

func TestGenericInterface(t *testing.T) {
	teacher := &Teacher[string]{
		Name: "Raven",
	}

	assert.Equal(t, "Raven", teacher.GetValue())
	teacher.SetValue("Eko")
	assert.Equal(t, "Eko", teacher.GetValue())
}

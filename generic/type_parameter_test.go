package generic

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Length[T any](param T) T {
	fmt.Println(param)
	return param
}

func TestLength(t *testing.T) {
	result := Length("Anya")
	// fmt.Println(result)
	assert.Equal(t, result, "Anya")

	resultNumber := Length(100)
	// fmt.Println(resultNumber)
	assert.Equal(t, resultNumber, 100)
}

func MultipleParameter[T any, K any](paramT T, paramK K) {
	fmt.Println(paramT)
	fmt.Println(paramK)
}

func TestMultipleParameter(t *testing.T) {
	MultipleParameter("Anya", 7)
	MultipleParameter("Void", 24)
}

func IsSame[T comparable](value1, value2 T) bool {
	// tipe data comparable hanya memuat tipe data yang bisa dibandingkan saja
	return value1 == value2
}

func TestComparable(t *testing.T) {
	assert.Equal(t, true, IsSame(2, 2))
}

// =====================================================

type Employee interface {
	GetName() string
}

type Developer struct {
	Name string
}

func (developer *Developer) GetName() string {
	return developer.Name
}

func GetName[T Employee](parameter T) string {
	return parameter.GetName()
}

func TestTypeInterface(t *testing.T) {
	a := Developer{
		Name: "Budi",
	}
	assert.Equal(t, "Budi", GetName(&a))
}

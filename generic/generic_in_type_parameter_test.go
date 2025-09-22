package generic

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func GetFirst[T []E, E any](data T) E {
	return data[0]
}

func TestGetFirst(t *testing.T) {
	names := []string{
		"Anya", "Void", "Yor",
	}

	first := GetFirst(names)
	assert.Equal(t, "Anya", first)
}

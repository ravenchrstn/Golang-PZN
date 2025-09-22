package generic

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type Number interface {
	int | int8 | int16 | int32 | int64 | float32 | float64 | string
}

func Min[T Number](first, second T) T {
	if first < second {
		return first
	}
	return second
}

func TestTypeSet(t *testing.T) {
	assert.Equal(t, 2, Min(2, 4))
}

package generic

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type Age int

type NumberApprox interface {
	~int | int8 | int16 | int32 | int64 | float32 | float64 | string
}

func MinApprox[T NumberApprox](first, second T) T {
	if first < second {
		return first
	}
	return second
}

func TestApproximation(t *testing.T) {
	assert.Equal(t, 2, MinApprox(Age(2), Age(7)))
}

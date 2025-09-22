package generic

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/exp/constraints"
)

func ExperimentalMin[T constraints.Ordered](first, second T) T {
	if first < second {
		return first
	}

	return second
}

func TestExperimental(t *testing.T) {
	assert.Equal(t, 20, ExperimentalMin(20, 50))
}

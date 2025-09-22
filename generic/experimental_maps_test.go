package generic

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExperimentalMaps(t *testing.T) {
	first := map[string]string{
		"Name": "Anya",
	}

	second := map[string]string{
		"Name": "Anya",
	}

	assert.True(t, maps.Equal(first, second))

	third := []string{"Anya"}

	fourth := []string{"Anya"}

	assert.True(t, slices.Equal(third, fourth))

}

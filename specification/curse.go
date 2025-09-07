package specifications

import (
	"testing"

	"github.com/alecthomas/assert/v2"
)

type MeanGreeter interface {
	Curse(name string) (string, error)
}

func CurseSpecification(t testing.TB, m MeanGreeter) {
	greeting, err := m.Curse("Jo")
	assert.NoError(t, err)
	assert.Equal(t, greeting, "f off, Jo")
}

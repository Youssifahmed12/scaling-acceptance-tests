package interactions_test

import (
	"testing"

	"github.com/Youssifahmed12/go-specs-greet/domain/interactions"
	specifications "github.com/Youssifahmed12/go-specs-greet/specification"
)

func TestCurse(t *testing.T) {
	specifications.CurseSpecification(
		t,
		specifications.MeanGreetAdapter(interactions.Curse),
	)
}

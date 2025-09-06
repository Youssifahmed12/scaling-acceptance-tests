package interactions_test

import (
	"testing"

	"github.com/Youssifahmed12/go-specs-greet/domain/interactions"
	specifications "github.com/Youssifahmed12/go-specs-greet/specification"
)

func TestGreet(t *testing.T) {
	specifications.GreetSpecification(
		t,
		specifications.GreetAdapter(interactions.Greet),
	)
}

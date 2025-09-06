package go_specs_greet_test

import (
	"testing"

	go_specs_greet "github.com/Youssifahmed12/go-specs-greet"
	specifications "github.com/Youssifahmed12/go-specs-greet/specification"
)

func TestGreet(t *testing.T) {
	specifications.GreetSpecification(
		t,
		specifications.GreetAdapter(go_specs_greet.Greet),
	)
}

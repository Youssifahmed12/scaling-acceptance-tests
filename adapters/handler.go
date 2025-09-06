package go_specs_greet

import (
	"fmt"
	"net/http"

	"github.com/Youssifahmed12/go-specs-greet/domain/interactions"
)

func Handler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	fmt.Fprintf(w, "Hello, %s", interactions.Greet(name))
}

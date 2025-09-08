package main

import (
	"net/http"

	"github.com/Youssifahmed12/go-specs-greet/adapters/httpserver"
)

func main() {

	http.ListenAndServe(":8080", httpserver.NewHandler())
}

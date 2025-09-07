package main_test

import (
	"fmt"
	"testing"

	"github.com/Youssifahmed12/go-specs-greet/adapters"
	"github.com/Youssifahmed12/go-specs-greet/adapters/grpcserver"
	specifications "github.com/Youssifahmed12/go-specs-greet/specification"
)

func TestGreeterServer(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	var (
		port   = "50051"
		driver = grpcserver.Driver{Addr: fmt.Sprintf("localhost:%s", port)}
	)

	adapters.StartDockerServer(t, port, "grpcserver")
	specifications.GreetSpecification(t, &driver)
	specifications.CurseSpecification(t, &driver)
}

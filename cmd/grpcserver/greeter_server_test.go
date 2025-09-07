package main_test

import (
	"fmt"
	"testing"

	"github.com/Youssifahmed12/go-specs-greet/adapters"
	"github.com/Youssifahmed12/go-specs-greet/adapters/grpcserver"
	specifications "github.com/Youssifahmed12/go-specs-greet/specification"
)

func TestGreeterServer(t *testing.T) {
	var (
		port           = "50051"
		dockerFilePath = "./cmd/grpcserver/Dockerfile"
		driver         = grpcserver.Driver{Addr: fmt.Sprintf("localhost:%s", port)}
	)

	adapters.StartDockerServer(t, port, dockerFilePath)
	specifications.GreetSpecification(t, &driver)
}

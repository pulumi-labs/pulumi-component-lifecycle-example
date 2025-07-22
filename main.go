package main

import (
	"context"
	"fmt"
	"os"

	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
	"github.com/pulumi/pulumi/sdk/v3/go/common/tokens"
)

func main() {
	provider, err := provider()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s", err.Error())
		os.Exit(1)
	}
	err = provider.Run(context.Background(), "static-page-component", "0.1.0")

	if err != nil {
		panic(err)
	}
}

func provider() (p.Provider, error) {
	return infer.NewProviderBuilder().
		WithNamespace("example.com").
		WithComponents(
			infer.ComponentF(NewStaticPage),
		).
		WithModuleMap(map[tokens.ModuleName]tokens.ModuleName{
			"static-page-component": "index",
		}).
		Build()
}

package main

import (
	"testing"

	"github.com/blang/semver"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	p "github.com/pulumi/pulumi-go-provider"
	"github.com/pulumi/pulumi-go-provider/infer"
	"github.com/pulumi/pulumi-go-provider/integration"
	"github.com/pulumi/pulumi/sdk/v3/go/common/tokens"
	"github.com/pulumi/pulumi/sdk/v3/go/property"
)

// static-page-component
func TestConstruct(t *testing.T) {

	myProvider, err := infer.NewProviderBuilder().
		WithNamespace("example.com").
		WithComponents(
			infer.ComponentF(NewStaticPage),
		).
		WithModuleMap(map[tokens.ModuleName]tokens.ModuleName{
			"static-page-component": "index",
		}).
		Build()
	require.NoError(t, err)

	server, err := integration.NewServer(
		t.Context(),
		"example.com",
		semver.MustParse("0.1.0"),
		integration.WithProvider(myProvider),
		integration.WithMocks(&integration.MockResourceMonitor{
			NewResourceF: func(args integration.MockResourceArgs) (string, property.Map, error) {
				// NewResourceF is called as the each resource is registered
				switch {
				case args.TypeToken == "aws:s3/bucketWebsiteConfigurationV2:BucketWebsiteConfigurationV2":
					assert.Equal(t, args.Name, "test-static-page-website")
					return args.Name, property.NewMap(map[string]property.Value{
						"websiteEndpoint": property.New("http://pulumi.com"),
					}), nil
				}
				return "", property.Map{}, nil
			},
		}),
	)
	require.NoError(t, err)

	// test the "static-page-component:index:StaticPage" component
	resp, err := server.Construct(p.ConstructRequest{
		Urn: "urn:pulumi:stack::project::static-page-component:index:StaticPage::test-static-page",
		Inputs: property.NewMap(map[string]property.Value{
			"indexContent": property.New("test content"),
		}),
	})
	require.NoError(t, err)
	require.Equal(t, property.NewMap(map[string]property.Value{
		"endpoint": property.New("http://pulumi.com"),
	}), resp.State)
}

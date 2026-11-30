package integration

import (
	"context"
	"net/http"

	"github.com/saasus-platform/saasus-sdk-go/client"
	"github.com/saasus-platform/saasus-sdk-go/generated/integrationapi"
	"github.com/saasus-platform/saasus-sdk-go/internal/sdkuseragent"
)

var (
	server = "https://api.saasus.io/v1/integration"
)

func withRequestEditorFns(c *integrationapi.Client) error {
	c.Client = sdkuseragent.WrapDoer(c.Client)
	c.RequestEditors = []integrationapi.RequestEditorFn{
		func(ctx context.Context, req *http.Request) error {
			client.SetReferer(ctx, req)
			client.SetTraceID(ctx, req)
			return client.SetSigV1(req)
		}}

	return nil
}

// IntegrationWithResponse returns a ClientWithResponses with RequestEditorFn that generates signatures.
func IntegrationWithResponse() (*integrationapi.ClientWithResponses, error) {
	clientWithResponse, err := integrationapi.NewClientWithResponses(server, withRequestEditorFns)
	if err != nil {
		return nil, err
	}

	return clientWithResponse, nil
}

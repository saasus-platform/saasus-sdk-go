package sdkuseragent_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/saasus-platform/saasus-sdk-go/generated/apilogapi"
	"github.com/saasus-platform/saasus-sdk-go/generated/authapi"
	"github.com/saasus-platform/saasus-sdk-go/generated/awsmarketplaceapi"
	"github.com/saasus-platform/saasus-sdk-go/generated/billingapi"
	"github.com/saasus-platform/saasus-sdk-go/generated/communicationapi"
	"github.com/saasus-platform/saasus-sdk-go/generated/integrationapi"
	"github.com/saasus-platform/saasus-sdk-go/generated/pricingapi"
	"github.com/saasus-platform/saasus-sdk-go/internal/sdkuseragent"
	"github.com/saasus-platform/saasus-sdk-go/modules/apilog"
	"github.com/saasus-platform/saasus-sdk-go/modules/auth"
	"github.com/saasus-platform/saasus-sdk-go/modules/awsmarketplace"
	"github.com/saasus-platform/saasus-sdk-go/modules/billing"
	"github.com/saasus-platform/saasus-sdk-go/modules/communication"
	"github.com/saasus-platform/saasus-sdk-go/modules/integration"
	"github.com/saasus-platform/saasus-sdk-go/modules/pricing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

const product = "SaaSus-SDK-go/" + sdkuseragent.Version

func ok(req *http.Request) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("{}")), Request: req}
}

// captureSent replaces the default transport, which the SDK's default
// http.Client uses, and records the User-Agent of every request sent.
func captureSent(t *testing.T) *[]string {
	t.Helper()
	t.Setenv("SAASUS_SAAS_ID", "test-saas")
	t.Setenv("SAASUS_API_KEY", "test-key")
	t.Setenv("SAASUS_SECRET_KEY", "test-secret")
	sent := &[]string{}
	original := http.DefaultTransport
	http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		*sent = append(*sent, strings.Join(req.Header.Values("User-Agent"), ", "))
		if !strings.HasPrefix(req.Header.Get("Authorization"), "SAASUSSIGV1 ") {
			t.Error("request is missing the SaaSus signature")
		}
		return ok(req), nil
	})
	t.Cleanup(func() { http.DefaultTransport = original })
	return sent
}

func TestSet(t *testing.T) {
	for _, test := range []struct {
		name, userAgent, want string
	}{
		{"default", "", product},
		{"custom", "Example/1.0", "Example/1.0 " + product},
		{"already present", "Example/1.0 " + product, "Example/1.0 " + product},
	} {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/v1/auth/auth-info", nil)
			req.Header.Set("User-Agent", test.userAgent)
			sdkuseragent.Set(req)
			if got := req.UserAgent(); got != test.want {
				t.Errorf("User-Agent = %q, want %q", got, test.want)
			}
		})
	}
}

func TestWrapDoerDoesNotWrapTwice(t *testing.T) {
	wrapped := sdkuseragent.WrapDoer(nil)
	if sdkuseragent.WrapDoer(wrapped) != wrapped {
		t.Error("WrapDoer wrapped an already wrapped Doer")
	}
}

func TestGetAuthInfoUserAgent(t *testing.T) {
	for _, test := range []struct {
		name   string
		editor authapi.RequestEditorFn
		want   string
	}{
		{"default", func(context.Context, *http.Request) error { return nil }, product},
		{
			// Per-call editors run after the client's editors, so the
			// identifier must be added when the request is sent.
			"per-call override",
			func(_ context.Context, req *http.Request) error {
				req.Header.Set("User-Agent", "MyApp/1.0")
				return nil
			},
			"MyApp/1.0 " + product,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			sent := captureSent(t)
			client, err := auth.AuthWithResponse()
			if err != nil {
				t.Fatal(err)
			}
			response, err := client.GetAuthInfo(context.Background(), test.editor)
			if err != nil {
				t.Fatal(err)
			}
			response.Body.Close()
			if len(*sent) != 1 || (*sent)[0] != test.want {
				t.Errorf("sent User-Agent = %q, want [%q]", *sent, test.want)
			}
		})
	}
}

func TestAllModulesSendUserAgent(t *testing.T) {
	doers := map[string]func() (sdkuseragent.HTTPDoer, error){
		"apilog": func() (sdkuseragent.HTTPDoer, error) {
			c, err := apilog.ApiLogWithResponse()
			if err != nil {
				return nil, err
			}
			return c.ClientInterface.(*apilogapi.Client).Client, nil
		},
		"auth": func() (sdkuseragent.HTTPDoer, error) {
			c, err := auth.AuthWithResponse()
			if err != nil {
				return nil, err
			}
			return c.ClientInterface.(*authapi.Client).Client, nil
		},
		"awsmarketplace": func() (sdkuseragent.HTTPDoer, error) {
			c, err := awsmarketplace.AwsMarketplaceWithResponse()
			if err != nil {
				return nil, err
			}
			return c.ClientInterface.(*awsmarketplaceapi.Client).Client, nil
		},
		"billing": func() (sdkuseragent.HTTPDoer, error) {
			c, err := billing.BillingWithResponse()
			if err != nil {
				return nil, err
			}
			return c.ClientInterface.(*billingapi.Client).Client, nil
		},
		"communication": func() (sdkuseragent.HTTPDoer, error) {
			c, err := communication.CommunicationWithResponse()
			if err != nil {
				return nil, err
			}
			return c.ClientInterface.(*communicationapi.Client).Client, nil
		},
		"integration": func() (sdkuseragent.HTTPDoer, error) {
			c, err := integration.IntegrationWithResponse()
			if err != nil {
				return nil, err
			}
			return c.ClientInterface.(*integrationapi.Client).Client, nil
		},
		"pricing": func() (sdkuseragent.HTTPDoer, error) {
			c, err := pricing.PricingWithResponse()
			if err != nil {
				return nil, err
			}
			return c.ClientInterface.(*pricingapi.Client).Client, nil
		},
	}
	for name, newDoer := range doers {
		t.Run(name, func(t *testing.T) {
			t.Setenv("SAASUS_SAAS_ID", "test-saas")
			original := http.DefaultTransport
			var got string
			http.DefaultTransport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
				got = req.UserAgent()
				return ok(req), nil
			})
			t.Cleanup(func() { http.DefaultTransport = original })

			doer, err := newDoer()
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodGet, "https://api.saasus.io/v1/"+name, nil)
			req.RequestURI = ""
			req.Header.Set("User-Agent", "MyApp/1.0")
			response, err := doer.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			response.Body.Close()
			if want := "MyApp/1.0 " + product; got != want {
				t.Errorf("sent User-Agent = %q, want %q", got, want)
			}
		})
	}
}

package sdkuseragent

import (
	"net/http"
	"strings"
)

const userAgent = "SaaSus-SDK-go/" + Version

// Set appends the SDK identifier to the request's User-Agent once.
func Set(req *http.Request) {
	current := strings.Join(req.Header.Values("User-Agent"), " ")
	for _, product := range strings.Fields(current) {
		if product == userAgent {
			return
		}
	}
	req.Header.Set("User-Agent", strings.TrimSpace(current+" "+userAgent))
}

// HTTPDoer matches the HttpRequestDoer interface of each generated client.
type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

type doer struct {
	next HTTPDoer
}

// Do runs after every request editor, including the ones passed per call, so
// a User-Agent set by the caller keeps the SDK identifier.
func (d doer) Do(req *http.Request) (*http.Response, error) {
	Set(req)
	return d.next.Do(req)
}

// WrapDoer returns a Doer that sets the SDK identifier just before sending.
// A nil next uses a default http.Client, as the generated NewClient does.
func WrapDoer(next HTTPDoer) HTTPDoer {
	if next == nil {
		next = &http.Client{}
	}
	if _, ok := next.(doer); ok {
		return next
	}
	return doer{next: next}
}

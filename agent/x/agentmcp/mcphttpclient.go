package agentmcp

import (
	"flag"
	"net/http"
)

func httpClientWithHeaders(headers map[string]string) (*http.Client, func()) {
	base := http.DefaultTransport
	var closeTransport func()
	if isolated, closeFn := mcpHTTPClient(); isolated != nil {
		base = isolated.Transport
		closeTransport = closeFn
	}
	if len(headers) == 0 {
		return &http.Client{Transport: base}, closeTransport
	}
	return &http.Client{Transport: &headerRoundTripper{
		base:    base,
		headers: headers,
	}}, closeTransport
}

type headerRoundTripper struct {
	base    http.RoundTripper
	headers map[string]string
}

func (h *headerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	for k, v := range h.headers {
		clone.Header.Set(k, v)
	}
	return h.base.RoundTrip(clone)
}

// mcpHTTPClient returns an isolated *http.Client and a close func when
// running inside tests, or (nil, nil) for production. During tests,
// httptest.Server.Close() calls
// http.DefaultTransport.CloseIdleConnections(), which disrupts
// any MCP client sharing that transport. When DefaultTransport
// is a *http.Transport it is cloned; otherwise a minimal
// transport with ProxyFromEnvironment is created as a fallback.
func mcpHTTPClient() (*http.Client, func()) {
	if flag.Lookup("test.v") == nil {
		return nil, nil
	}
	var tr *http.Transport
	if dt, ok := http.DefaultTransport.(*http.Transport); ok {
		tr = dt.Clone()
	} else {
		tr = &http.Transport{
			Proxy: http.ProxyFromEnvironment,
		}
	}
	// Close connections as soon as their streams finish so HTTP/2
	// clientConn readLoop goroutines do not outlive a closed transport
	// when CloseIdleConnections races with async stream cleanup.
	tr.DisableKeepAlives = true
	client := &http.Client{Transport: tr}
	return client, client.CloseIdleConnections
}

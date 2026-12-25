package httpmirror

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/wzshiming/hostmatcher"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestMirrorHandler_Allowlist(t *testing.T) {
	rules := []string{"example.com/a/**", "*.example.org/**", "files.test/dir/*", "files.test/exact", "bare.test"}
	tests := []struct {
		name              string
		rules             []string
		message           string
		host              string
		baseDomain        string
		hostFromFirstPath bool
		target            string
		wantStatus        int
		wantBody          string
	}{
		{name: "no allowlist", target: "http://other.com/x", wantStatus: 200},
		{name: "path allowed", rules: rules, target: "http://example.com/a/b/c", wantStatus: 200},
		{name: "host case and port ignored", rules: rules, target: "http://EXAMPLE.com:443/a/b", wantStatus: 200},
		{name: "path denied", rules: rules, target: "http://example.com/b/c", wantStatus: 403, wantBody: "example.com/b/c is not allowed\n"},
		{name: "dot segments denied", rules: rules, target: "http://example.com/a/%2e%2e/b/c", wantStatus: 403},
		{name: "host denied", rules: rules, target: "http://other.com/a/b", wantStatus: 403},
		{name: "similar host denied", rules: rules, target: "http://notexample.com/a/b", wantStatus: 403},
		{name: "subdomain allowed", rules: rules, target: "http://dl.example.org/x/y", wantStatus: 200},
		{name: "wildcard excludes apex", rules: rules, target: "http://example.org/x", wantStatus: 403},
		{name: "single level", rules: rules, target: "http://files.test/dir/x", wantStatus: 200},
		{name: "single level denies nested", rules: rules, target: "http://files.test/dir/x/y", wantStatus: 403},
		{name: "exact", rules: rules, target: "http://files.test/exact", wantStatus: 200},
		{name: "rule without path", rules: rules, target: "http://bare.test/x", wantStatus: 403},
		{name: "custom message", rules: rules, message: "nope", target: "http://other.com/x", wantStatus: 403, wantBody: "nope\n"},
		{name: "first path allowed", rules: rules, hostFromFirstPath: true, target: "http://mirror.test/example.com/a/b", wantStatus: 200},
		{name: "first path denied", rules: rules, hostFromFirstPath: true, target: "http://example.com/other.com/a/b", wantStatus: 403},
		{name: "fixed host", rules: rules, host: "example.com", target: "http://other.com/a/b", wantStatus: 200},
		{name: "base domain stripped", rules: rules, baseDomain: ".mirror.test", target: "http://example.com.mirror.test/a/b", wantStatus: 200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requested := false
			m := &MirrorHandler{
				Client: &http.Client{Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
					requested = true
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{},
						Body:       io.NopCloser(strings.NewReader("ok")),
						Request:    r,
					}, nil
				})},
				Host:                  tt.host,
				BaseDomain:            tt.baseDomain,
				HostFromFirstPath:     tt.hostFromFirstPath,
				AllowlistBlockMessage: tt.message,
			}
			if tt.rules != nil {
				m.Allowlist = hostmatcher.NewMatcher(tt.rules)
			}

			w := httptest.NewRecorder()
			m.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tt.target, nil))

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && w.Body.String() != tt.wantBody {
				t.Errorf("body = %q, want %q", w.Body.String(), tt.wantBody)
			}
			if want := tt.wantStatus == http.StatusOK; requested != want {
				t.Errorf("source requested = %v, want %v", requested, want)
			}
		})
	}
}

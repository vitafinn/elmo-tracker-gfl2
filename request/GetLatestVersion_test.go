package request

import (
	"errors"
	"net/http"
	"testing"
)

type releaseTransport func(*http.Request) (*http.Response, error)

func (f releaseTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestLatestReleaseVersion(t *testing.T) {
	const repository = "Owner/Tracker"
	const latestURL = "https://github.com/Owner/Tracker/releases/latest"
	const tag = "/Owner/Tracker/releases/tag/v0.2.10"
	tests := []struct {
		name     string
		status   int
		location string
		want     string
	}{
		{"absolute", 302, "https://github.com" + tag, "0.2.10"},
		{"relative", 302, tag, "0.2.10"},
		{"repository case and build metadata", 302, "/owner/tracker/releases/tag/0.2.10+build.5", "0.2.10+build.5"},
		{"offline", 0, "", ""},
		{"not a redirect", 200, tag, ""},
		{"private or missing", 404, "", ""},
		{"rate limited", 429, "", ""},
		{"missing location", 302, "", ""},
		{"malformed location", 302, "https://[::", ""},
		{"foreign host", 302, "https://example.com" + tag, ""},
		{"insecure scheme", 302, "http://github.com" + tag, ""},
		{"credentials", 302, "https://user@github.com" + tag, ""},
		{"port", 302, "https://github.com:443" + tag, ""},
		{"query", 302, tag + "?download=1", ""},
		{"fragment", 302, tag + "#download", ""},
		{"other repository", 302, "/Owner/Other/releases/tag/v0.2.10", ""},
		{"other owner", 302, "/Other/Tracker/releases/tag/v0.2.10", ""},
		{"asset", 302, "/Owner/Tracker/releases/download/v0.2.10/Tracker.exe", ""},
		{"encoded separator", 302, "/Owner/Tracker/releases/tag%2Fv0.2.10", ""},
		{"prerelease", 302, tag + "-rc.1", ""},
		{"invalid version", 302, "/Owner/Tracker/releases/tag/v0.02.10", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			transport := releaseTransport(func(req *http.Request) (*http.Response, error) {
				calls++
				if req.Method != http.MethodHead || req.URL.String() != latestURL || req.URL.User != nil || req.Header.Get("Authorization") != "" || req.Header.Get("Cookie") != "" {
					t.Fatalf("unexpected release request: %s %s", req.Method, req.URL)
				}
				if _, ok := req.Context().Deadline(); !ok {
					t.Fatal("release request must have a deadline")
				}
				if tt.status == 0 {
					return nil, errors.New("offline")
				}
				return &http.Response{StatusCode: tt.status, Header: http.Header{"Location": {tt.location}}}, nil
			})
			got := latestReleaseVersion(repository, transport)
			if got != tt.want || calls != 1 {
				t.Fatalf("got %q with %d requests, want %q with one request", got, calls, tt.want)
			}
		})
	}
}

func TestLatestReleaseVersionSkipsUnconfiguredOrInvalidRepository(t *testing.T) {
	transport := releaseTransport(func(*http.Request) (*http.Response, error) {
		t.Fatal("invalid repository must stay offline")
		return nil, nil
	})
	for _, repository := range []string{"", "https://github.com/Owner/Tracker", "Owner/..", "Owner/Tracker?x=1", "Owner/Tracker/extra"} {
		if got := latestReleaseVersion(repository, transport); got != "" {
			t.Errorf("got version %q for invalid repository %q", got, repository)
		}
	}
}

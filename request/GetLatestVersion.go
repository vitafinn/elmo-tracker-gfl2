package request

import (
	"net/http"
	"regexp"
	"strings"
	"time"
)

var releaseRepositoryPattern = regexp.MustCompile(`^[A-Za-z0-9-]+/[A-Za-z0-9_.-]+$`)
var stableReleaseTagPattern = regexp.MustCompile(`^v?(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`)

// GetLatestVersion reads GitHub's public release redirect without following it.
// An empty version means no validated release could be found.
func GetLatestVersion(repository string) string {
	return latestReleaseVersion(repository, http.DefaultTransport)
}

func latestReleaseVersion(repository string, transport http.RoundTripper) string {
	if !releaseRepositoryPattern.MatchString(repository) || strings.HasSuffix(repository, "/.") || strings.HasSuffix(repository, "/..") {
		return ""
	}

	client := http.Client{
		Transport: transport,
		Timeout:   4 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequest(http.MethodHead, "https://github.com/"+repository+"/releases/latest", nil)
	if err != nil {
		return ""
	}
	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther, http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
	default:
		return ""
	}
	redirect := resp.Header.Get("Location")
	if redirect == "" {
		return ""
	}
	location, err := req.URL.Parse(redirect)
	if err != nil || location.Scheme != "https" || !strings.EqualFold(location.Host, "github.com") || location.User != nil ||
		location.ForceQuery || location.RawQuery != "" || location.Fragment != "" ||
		strings.Contains(strings.ToLower(location.EscapedPath()), "%2f") {
		return ""
	}

	repositoryPath, tag, ok := strings.Cut(location.Path, "/releases/tag/")
	if !ok || !strings.EqualFold(repositoryPath, "/"+repository) || !stableReleaseTagPattern.MatchString(tag) {
		return ""
	}
	return strings.TrimPrefix(tag, "v")
}

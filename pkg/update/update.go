// Package update checks the project's GitHub releases for newer versions.
package update

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	// Owner and Repo identify the GitHub repository hosting the releases.
	Owner = "internetson"
	Repo  = "ToothTray-go"

	// RepoURL is the project repository page.
	RepoURL = "https://github.com/internetson/ToothTray-go"
	// ReleasesPageURL is the human-facing releases page.
	ReleasesPageURL = RepoURL + "/releases"

	apiBase   = "https://api.github.com"
	userAgent = "ToothTray-go"
)

// Release describes the latest published release.
type Release struct {
	Tag string // e.g. "v1.0.2"
	URL string // release page, may be empty
}

// Client queries the GitHub releases API.
type Client struct {
	HTTP *http.Client

	// apiBase overrides the GitHub API root (used by tests).
	apiBase string
}

// NewClient returns a Client with a sane timeout.
func NewClient() *Client {
	return &Client{
		HTTP:    &http.Client{Timeout: 10 * time.Second},
		apiBase: apiBase,
	}
}

// Latest fetches the latest non-draft, non-prerelease release.
func (c *Client) Latest() (*Release, error) {
	base := c.apiBase
	if base == "" {
		base = apiBase
	}
	endpoint := fmt.Sprintf("%s/repos/%s/%s/releases/latest", base, Owner, Repo)

	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github api: %s", resp.Status)
	}

	var payload struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	if payload.TagName == "" {
		return nil, fmt.Errorf("github api: empty tag name")
	}

	return &Release{Tag: payload.TagName, URL: payload.HTMLURL}, nil
}

// ParseVersion parses "v1.2.3", "1.2.3" or "1.2" into numeric parts.
// Pre-release and build suffixes ("-beta", "+build") are ignored.
func ParseVersion(v string) ([3]int, bool) {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	if v == "" {
		return [3]int{}, false
	}
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}

	parts := strings.Split(v, ".")
	if len(parts) > 3 {
		return [3]int{}, false
	}

	var out [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return [3]int{}, false
		}
		out[i] = n
	}
	return out, true
}

// Compare compares two versions: 1 if a is newer than b, -1 if older, 0 if
// equal. ok is false when either version cannot be parsed (e.g. "dev").
func Compare(a, b string) (int, bool) {
	av, aok := ParseVersion(a)
	bv, bok := ParseVersion(b)
	if !aok || !bok {
		return 0, false
	}

	for i := 0; i < 3; i++ {
		if av[i] > bv[i] {
			return 1, true
		}
		if av[i] < bv[i] {
			return -1, true
		}
	}
	return 0, true
}

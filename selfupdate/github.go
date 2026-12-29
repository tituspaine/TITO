package selfupdate

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Repo is intentionally empty: this research archive has no update provider.
const Repo = ""

// ErrUpdatesDisabled is returned by every disabled update entry point.
var ErrUpdatesDisabled = errors.New("self-updates are disabled in this research archive")

// Release retains the historical data shape for source compatibility.
type Release struct {
	TagName     string    `json:"tag_name"`
	Name        string    `json:"name"`
	Body        string    `json:"body"`
	Draft       bool      `json:"draft"`
	Prerelease  bool      `json:"prerelease"`
	PublishedAt time.Time `json:"published_at"`
	HTMLURL     string    `json:"html_url"`
	Assets      []Asset   `json:"assets"`
}

// Asset retains the historical release metadata shape.
type Asset struct {
	Name   string `json:"name"`
	URL    string `json:"browser_download_url"`
	APIURL string `json:"url"`
	Size   int64  `json:"size"`
}

func (a Asset) downloadURL() string {
	if a.APIURL != "" {
		return a.APIURL
	}
	return a.URL
}

type disabledUpdateTransport struct{}

func (disabledUpdateTransport) RoundTrip(_ *http.Request) (*http.Response, error) {
	return nil, ErrUpdatesDisabled
}

// NewClient returns a fail-closed client that cannot perform network requests.
func NewClient(_ string) *http.Client {
	return &http.Client{
		Transport: disabledUpdateTransport{},
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return ErrUpdatesDisabled
		},
	}
}

// checkURL rejects all update destinations.
func checkURL(_ *url.URL) error {
	return ErrUpdatesDisabled
}

// FetchLatest never contacts an external release provider.
func FetchLatest(_ context.Context, _ *http.Client) (*Release, error) {
	return nil, ErrUpdatesDisabled
}

// AssetName formats historical asset names without accessing a network.
func AssetName(tag, goos, goarch string) string {
	return fmt.Sprintf("artex-%s-%s-%s.zip", strings.TrimPrefix(tag, "v"), goos, goarch)
}

// FindAsset searches local release metadata only.
func (r *Release) FindAsset(name string) (Asset, bool) {
	for _, a := range r.Assets {
		if strings.EqualFold(a.Name, name) {
			return a, true
		}
	}
	return Asset{}, false
}

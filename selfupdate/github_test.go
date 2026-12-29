package selfupdate

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

type blockedRequestProbe struct {
	t *testing.T
}

func (p blockedRequestProbe) RoundTrip(_ *http.Request) (*http.Response, error) {
	p.t.Fatal("disabled updater attempted a network request")
	return nil, ErrUpdatesDisabled
}

func TestDisabledUpdateBoundaries(t *testing.T) {
	ctx := context.Background()
	client := &http.Client{Transport: blockedRequestProbe{t: t}}

	if rel, err := FetchLatest(ctx, client); rel != nil || !errors.Is(err, ErrUpdatesDisabled) {
		t.Fatal("release retrieval must be disabled")
	}
	if err := Stage(ctx, client, nil, "", nil); !errors.Is(err, ErrUpdatesDisabled) {
		t.Fatal("update staging must be disabled")
	}
	if body, err := get(ctx, client, "https://example.invalid/"); body != nil || !errors.Is(err, ErrUpdatesDisabled) {
		t.Fatal("update downloads must be disabled")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://example.invalid/", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp, err := NewClient("").Do(req); resp != nil || !errors.Is(err, ErrUpdatesDisabled) {
		t.Fatal("update HTTP client must fail closed")
	}
}

func TestDisabledUpdateActivation(t *testing.T) {
	action, state := Bootstrap()
	if action != Continue || state.Pending || state.RolledBack || state.FailedStage {
		t.Fatal("startup must not activate or roll back an update")
	}
	if HasBackup() {
		t.Fatal("rollback must not be advertised")
	}
	if err := Rollback(); !errors.Is(err, ErrUpdatesDisabled) {
		t.Fatal("rollback must be disabled")
	}
}

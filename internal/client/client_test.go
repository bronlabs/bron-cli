package client

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sdkhttp "github.com/bronlabs/bron-sdk-go/sdk/http"

	"github.com/bronlabs/bron-api-toolkit/mcptools"

	"github.com/bronlabs/bron-cli/internal/auth"
	"github.com/bronlabs/bron-cli/internal/config"
)

func TestWrapAPIErrorMapsSDKError(t *testing.T) {
	src := &sdkhttp.APIError{Status: 409, Code: "conflict", Message: "external id taken", RequestID: "req-9"}
	var out *mcptools.APIError
	if !errors.As(WrapAPIError(src), &out) {
		t.Fatal("WrapAPIError did not yield *mcptools.APIError")
	}
	if out.Status != 409 || out.Code != "conflict" || out.Message != "external id taken" || out.RequestID != "req-9" {
		t.Fatalf("fields not preserved: %+v", out)
	}
}

func TestWrapAPIErrorPassesThroughNonAPIError(t *testing.T) {
	base := errors.New("dial tcp: timeout")
	if got := WrapAPIError(base); got != base {
		t.Fatalf("non-APIError should pass through unchanged, got %v", got)
	}
}

func TestDoSendsEmptyObjectForPostWithoutBody(t *testing.T) {
	bodies := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		bodies[r.Method] = string(b)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	pair, err := auth.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	jwk, err := pair.Private.MarshalCompact()
	if err != nil {
		t.Fatal(err)
	}
	cli, err := New(&config.Profile{Workspace: "wexample", BaseURL: srv.URL, APIKey: jwk})
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]string{http.MethodPost: "{}", http.MethodGet: "", http.MethodDelete: ""}
	for method := range want {
		var out any
		if err := cli.Do(context.Background(), method, "/x", nil, nil, nil, &out); err != nil {
			t.Fatalf("%s: %v", method, err)
		}
		if bodies[method] != want[method] {
			t.Errorf("%s body = %q, want %q", method, bodies[method], want[method])
		}
	}
}

func TestWorkspaceIsRequiredOnlyByPathsThatCarryIt(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	pair, err := auth.GenerateKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	jwk, err := pair.Private.MarshalCompact()
	if err != nil {
		t.Fatal(err)
	}
	cli, err := New(&config.Profile{BaseURL: srv.URL, APIKey: jwk})
	if err != nil {
		t.Fatal(err)
	}

	var out any
	if err := cli.Do(context.Background(), http.MethodGet, "/workspaces", nil, nil, nil, &out); err != nil {
		t.Errorf("GET /workspaces: %v", err)
	}
	if err := cli.Do(context.Background(), http.MethodGet, "/workspaces/{workspaceId}/accounts", nil, nil, nil, &out); err == nil || !strings.Contains(err.Error(), "workspace not set") {
		t.Errorf("a workspace path without a workspace: got %v", err)
	}
	if len(paths) != 1 || paths[0] != "/workspaces" {
		t.Errorf("requests sent: %v", paths)
	}
}

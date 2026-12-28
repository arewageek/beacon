package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func call(t *testing.T, apiStatus int, branch string) (*mcp.CallToolResult, string) {
	t.Helper()

	authorization := ""
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization = r.Header.Get("Authorization")
		w.WriteHeader(apiStatus)
	}))
	t.Cleanup(api.Close)

	ctx := context.Background()
	serverSide, clientSide := mcp.NewInMemoryTransports()
	if _, err := newServer(config{apiURL: api.URL, token: "secret"}, api.Client()).Connect(ctx, serverSide, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, clientSide, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "announce_pr",
		Arguments: map[string]any{"branch": branch, "pr_url": "https://bitbucket.org/acme/site/pull-requests/1"},
	})
	if err != nil {
		t.Fatal(err)
	}

	return result, authorization
}

func TestAnnouncePRCallsTheAPIWithTheToken(t *testing.T) {
	result, authorization := call(t, http.StatusAccepted, "BIPW-1-thing")

	if result.IsError || authorization != "Bearer secret" {
		t.Fatalf("error=%v authorization=%q", result.IsError, authorization)
	}
}

func TestAnnouncePRReportsFailure(t *testing.T) {
	if result, _ := call(t, http.StatusBadGateway, "BIPW-1-thing"); !result.IsError {
		t.Fatal("expected a tool error")
	}
}

func TestAnnouncePRRefusesBadInputWithoutCalling(t *testing.T) {
	result, authorization := call(t, http.StatusAccepted, "<b>")

	if !result.IsError || authorization != "" {
		t.Fatalf("error=%v authorization=%q", result.IsError, authorization)
	}
}

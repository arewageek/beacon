package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/arewageek/beacon/apps/beacon/internal/utils"
)

const (
	testToken = "0123456789abcdef0123456789abcdef"
	validBody = `{"branch":"BIPW-1-thing","pr_url":"https://bitbucket.org/acme/site/pull-requests/1"}`
)

func post(t *testing.T, flowStatus int, token, body string) (int, string) {
	t.Helper()

	received := ""
	flow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		received = string(data)
		w.WriteHeader(flowStatus)
	}))
	t.Cleanup(flow.Close)

	handler := newHandler(utils.Config{FlowURL: flow.URL, Token: testToken, Author: "Jane Doe"}, flow.Client())
	req := httptest.NewRequest(http.MethodPost, "/announce", strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)

	return res.Code, received
}

func TestAnnounceForwardsWhatTheFlowReads(t *testing.T) {
	status, received := post(t, http.StatusAccepted, testToken, validBody)

	want := `{"actor":{"display_name":"Jane Doe"},"pullrequest":{"links":{"html":{"href":"https://bitbucket.org/acme/site/pull-requests/1"}},"source":{"branch":{"name":"BIPW-1-thing"}},"title":"BIPW-1-thing"}}`
	if status != http.StatusAccepted || received != want {
		t.Fatalf("got %d and %s", status, received)
	}
}

func TestAnnounceRefusals(t *testing.T) {
	cases := map[string]struct {
		token, body string
		status      int
	}{
		"no token":           {"", validBody, http.StatusUnauthorized},
		"wrong token":        {"nope", validBody, http.StatusUnauthorized},
		"not json":           {testToken, "x", http.StatusBadRequest},
		"unknown field":      {testToken, `{"branch":"a","pr_url":"b","extra":1}`, http.StatusBadRequest},
		"markup in branch":   {testToken, `{"branch":"<b>","pr_url":"https://bitbucket.org/a/b/pull-requests/1"}`, http.StatusUnprocessableEntity},
		"another host":       {testToken, `{"branch":"a","pr_url":"https://example.com/a/b/pull-requests/1"}`, http.StatusUnprocessableEntity},
		"lookalike host":     {testToken, `{"branch":"a","pr_url":"https://bitbucket.org.example.com/a/b/pull-requests/1"}`, http.StatusUnprocessableEntity},
		"plain http":         {testToken, `{"branch":"a","pr_url":"http://bitbucket.org/a/b/pull-requests/1"}`, http.StatusUnprocessableEntity},
		"not a pull request": {testToken, `{"branch":"a","pr_url":"https://bitbucket.org/a/b"}`, http.StatusUnprocessableEntity},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			status, received := post(t, http.StatusAccepted, c.token, c.body)

			if status != c.status || received != "" {
				t.Fatalf("got %d, flow received %q", status, received)
			}
		})
	}
}

func TestAnnounceReportsAFlowThatRefuses(t *testing.T) {
	if status, _ := post(t, http.StatusUnauthorized, testToken, validBody); status != http.StatusBadGateway {
		t.Fatalf("got %d", status)
	}
}

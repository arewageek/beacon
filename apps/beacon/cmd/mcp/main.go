// Command mcp is a stdio MCP server with one tool, which asks the beacon API to announce a pull request.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/arewageek/beacon/apps/beacon/internal/announce"
)

type config struct {
	apiURL string
	token  string
}

func newServer(cfg config, client *http.Client) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "beacon", Version: "0.1.0"}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "announce_pr",
		Description: "Post a newly opened Bitbucket pull request to the team's Teams chat, under the user's name. Call once per pull request.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, req announce.Request) (*mcp.CallToolResult, any, error) {
		if err := send(ctx, client, cfg, req); err != nil {
			return nil, nil, err
		}

		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Announced " + req.PRURL}}}, nil, nil
	})

	return server
}

func send(ctx context.Context, client *http.Client, cfg config, req announce.Request) error {
	if err := req.Validate(); err != nil {
		return err
	}

	body, err := json.Marshal(req)
	if err != nil {
		return err
	}

	out, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.apiURL+"/announce", bytes.NewReader(body))
	if err != nil {
		return err
	}
	out.Header.Set("Content-Type", "application/json")
	out.Header.Set("Authorization", "Bearer "+cfg.token)

	res, err := client.Do(out)
	if err != nil {
		return fmt.Errorf("could not reach the beacon API: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusAccepted {
		answer, _ := io.ReadAll(io.LimitReader(res.Body, 512))

		return fmt.Errorf("beacon API answered %s: %s", res.Status, strings.TrimSpace(string(answer)))
	}

	return nil
}

// configFromEnv refuses plain http except to this machine, since the token travels with the request.
func configFromEnv() (config, error) {
	cfg := config{apiURL: strings.TrimRight(os.Getenv("BEACON_URL"), "/"), token: os.Getenv("BEACON_TOKEN")}

	u, err := url.Parse(cfg.apiURL)
	if err != nil || cfg.token == "" || u.Host == "" {
		return cfg, errors.New("set BEACON_URL and BEACON_TOKEN")
	}

	local := u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1"
	if u.Scheme != "https" && (u.Scheme != "http" || !local) {
		return cfg, errors.New("BEACON_URL must be https")
	}

	return cfg, nil
}

func main() {
	cfg, err := configFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	// Redirects are not followed, so the token only ever goes to the configured address.
	client := &http.Client{Timeout: 25 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}

	if err := newServer(cfg, client).Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}

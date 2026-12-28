// Package announce holds what the API and the MCP server agree on.
package announce

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"

	"github.com/arewageek/beacon/apps/beacon/internal/utils"
)

var (
	// Teams renders the message as HTML, so a branch is held to characters that cannot be markup.
	branchPattern = regexp.MustCompile(`^[A-Za-z0-9._/-]{1,255}$`)
	prURLPattern  = regexp.MustCompile(`^https://bitbucket\.org/[\w.-]+/[\w.-]+/pull-requests/[0-9]+$`)
)

// Request is the body of POST /announce.
type Request struct {
	Branch string `json:"branch" jsonschema:"the branch the pull request was opened from"`
	PRURL  string `json:"pr_url" jsonschema:"the pull request's https://bitbucket.org URL"`
}

// Validate refuses anything that is not a plain branch name and a Bitbucket pull request link.
func (r Request) Validate() error {
	if !branchPattern.MatchString(r.Branch) {
		return errors.New("branch must be 1-255 letters, digits, '.', '_', '/' or '-'")
	}

	if !prURLPattern.MatchString(r.PRURL) {
		return errors.New("pr_url must look like https://bitbucket.org/{workspace}/{repo}/pull-requests/{number}")
	}

	return nil
}

// Forward sends the flow the parts of Bitbucket's "pull request created" event that it reads.
func Forward(ctx context.Context, client *http.Client, cfg utils.Config, req Request) error {
	body, err := json.Marshal(map[string]any{
		"actor": map[string]any{"display_name": cfg.Author},
		"pullrequest": map[string]any{
			"title":  req.Branch,
			"source": map[string]any{"branch": map[string]any{"name": req.Branch}},
			"links":  map[string]any{"html": map[string]any{"href": req.PRURL}},
		},
	})
	if err != nil {
		return err
	}

	out, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.FlowURL, bytes.NewReader(body))
	if err != nil {
		return errors.New("FLOW_URL is not a valid URL")
	}
	out.Header.Set("Content-Type", "application/json")

	res, err := client.Do(out)
	if err != nil {
		// The client's error quotes the URL, which is a secret.
		return errors.New("could not reach the flow")
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return errors.New("flow answered " + res.Status)
	}

	return nil
}

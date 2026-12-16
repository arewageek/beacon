// Package announce holds what the API and the MCP server agree on.
package announce

import (
	"errors"
	"net/url"
	"regexp"
)

// Request is the body of POST /announce.
type Request struct {
	Branch string `json:"branch" jsonschema:"the branch the pull request was opened from"`
	PRURL  string `json:"pr_url" jsonschema:"the pull request's https://bitbucket.org URL"`
}

var (
	// Teams renders the message as HTML, so a branch is held to characters that cannot be markup.
	branchPattern = regexp.MustCompile(`^[A-Za-z0-9._/-]{1,255}$`)
	prPathPattern = regexp.MustCompile(`^/[A-Za-z0-9._-]+/[A-Za-z0-9._-]+/pull-requests/[0-9]+$`)
)

// Validate refuses anything that is not a plain branch name and a Bitbucket pull request link.
func (r Request) Validate() error {
	if !branchPattern.MatchString(r.Branch) {
		return errors.New("branch must be 1-255 letters, digits, '.', '_', '/' or '-'")
	}

	u, err := url.Parse(r.PRURL)
	if err != nil || u.Scheme != "https" || u.Host != "bitbucket.org" || u.User != nil ||
		u.RawQuery != "" || u.Fragment != "" || !prPathPattern.MatchString(u.Path) {
		return errors.New("pr_url must look like https://bitbucket.org/{workspace}/{repo}/pull-requests/{number}")
	}

	return nil
}

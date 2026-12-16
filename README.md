# beacon

Announces a pull request in a Teams chat. An MCP tool calls a small API, which forwards to a
Power Automate flow that posts the message.

    Claude → announce_pr (cmd/mcp) → POST /announce (cmd/api) → Power Automate → Teams

## API

| Variable | Meaning |
| --- | --- |
| `FLOW_URL` | The flow's HTTP URL. Secret. |
| `BEACON_TOKEN` | Shared secret callers send; 32+ characters. `openssl rand -hex 32` |
| `BEACON_AUTHOR` | Your Bitbucket display name; the flow only posts for it |
| `PORT` | Defaults to 8080 |

Deploy the `Dockerfile` to any container host that gives you HTTPS, and set the variables there.

    curl -X POST https://beacon.example.com/announce \
      -H "Authorization: Bearer $BEACON_TOKEN" -H 'Content-Type: application/json' \
      -d '{"branch":"my-branch","pr_url":"https://bitbucket.org/acme/site/pull-requests/1"}'

`GET /healthz` answers 200 when it is up.

## MCP server

    go build -o bin/beacon-mcp ./cmd/mcp

    read -rsp 'Token: ' BEACON_TOKEN
    claude mcp add beacon --scope user \
      -e BEACON_URL=https://beacon.example.com -e BEACON_TOKEN="$BEACON_TOKEN" \
      -- "$PWD/bin/beacon-mcp"
    unset BEACON_TOKEN

Claude Code stores the token in `~/.claude.json`.

## Tests

    go test ./...

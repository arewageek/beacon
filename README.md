# beacon

Beacon tells your team about your new pull requests, so you don't have to write the message
yourself.

## What it does

When Claude opens a pull request for you, or when you ask it to announce one, beacon posts a
message in your team's chat on Microsoft Teams. The message goes out under your name and looks
like this:

> Hi everyone,
>
> I have a PR on Acme
>
> **Branch:** ACME-12-add-dark-mode
>
> **Url:** https://bitbucket.org/acme/website/pull-requests/42
>
> Thanks!

The greeting can be customized however you want.

## Why it exists

A pull request that nobody knows about waits for review. Having Bitbucket announce it by itself
needs admin rights on the repository, and beacon does the job without them.

## How it works

1. You ask Claude to announce a pull request.
2. Claude hands beacon the branch name and the pull request link.
3. Beacon checks them and passes them on to a Power Automate flow.
4. The flow writes the message and posts it in the chat.

The wording of the message and the chat it goes to are both set in the flow, so you can change
them without touching beacon.

## What keeps it safe

- Only someone holding your secret key can send an announcement through beacon.
- It accepts only Bitbucket pull request links and ordinary branch names, so nobody can slip
  other content into your chat.
- The private address of your flow stays with beacon and is never given to Claude.

## Set it up for your team

Each person runs their own copy, with their own flow and their own key.

You need:

- Go 1.27.5 or later
- Claude Code
- Power Automate. The web request trigger may need a premium licence.
- A place that can run a Docker container and gives it an HTTPS address

### 1. Create the flow

1. In Power Automate, create a flow that starts with **When an HTTP request is received**. Set who
   can trigger it to **Anyone**.
2. Add the Teams action **Post message in a chat or channel**, and pick your chat.
3. In the message box, switch to the code view (`</>`), paste this and save while still in code
   view:

   ```html
   <p>Hi everyone,</p>
   <p>I have a PR</p>
   <p>Branch: @{triggerBody()?['pullrequest']?['source']?['branch']?['name']}</p>
   <p>Url: <a href="@{triggerBody()?['pullrequest']?['links']?['html']?['href']}">@{triggerBody()?['pullrequest']?['links']?['html']?['href']}</a></p>
   <p>Thanks!</p>
   ```

4. Copy the trigger's URL. Keep it private: anyone who has it can post to your chat.

Try it with a test chat first.

### 2. Run beacon

Deploy this repository using its `Dockerfile`, with these settings:

| Name | Value |
| --- | --- |
| `FLOW_URL` | The URL you copied from the flow |
| `BEACON_TOKEN` | A secret key of at least 32 characters. Make one with `openssl rand -hex 32` |
| `BEACON_AUTHOR` | Your name, as Bitbucket shows it |
| `PORT` | Only if your host needs something other than 8080 |

If your host offers a health check, point it at `/health`. Opening that address should show `ok`.

### 3. Connect Claude Code

```bash
git clone https://github.com/arewageek/beacon.git
cd beacon
go build -C apps/beacon -o "$PWD/bin/beacon-mcp" ./cmd/mcp

read -rsp 'Token: ' BEACON_TOKEN; echo
claude mcp add beacon --scope user \
  -e BEACON_URL=https://your-beacon-address -e BEACON_TOKEN="$BEACON_TOKEN" \
  -- "$PWD/bin/beacon-mcp"
unset BEACON_TOKEN
```

Use the same key as in step 2. Claude Code keeps it in `~/.claude.json`.

Restart Claude Code, then ask it to announce one of your pull requests.

## Working on this repository

Each project lives in its own folder with its own tools.

| Folder | What goes there |
| --- | --- |
| `apps/beacon` | The API and the MCP server, in Go |
| `sdks/<language>` | One folder per SDK. None yet |
| `docs/learn` | Notes on why things are the way they are |

`make test` tests every project and `make build` puts the programs in `bin/`. When you add a
project, add it to the `Makefile`.

### Inside `apps/beacon`

| Folder | What it does |
| --- | --- |
| `cmd/api` | Starts the API, sets up its routes and answers `/announce` |
| `cmd/mcp` | The MCP server that Claude Code runs |
| `internal/announce` | What an announcement is, the checks on it and sending it to the flow |
| `internal/middleware` | The secret key check |
| `internal/utils` | Settings read from the environment, and the JSON reply |

### Run the tests

```bash
make test
```

The tests use a stand-in for the flow, so nothing is posted to your chat.

### Run the API on your machine

This starts it with a throwaway key and a flow address that leads nowhere, so nothing is posted:

```bash
FLOW_URL=http://localhost:9 \
BEACON_AUTHOR='Your Name' \
BEACON_TOKEN="$(openssl rand -hex 32)" \
go run -C apps/beacon ./cmd/api
```

In a second terminal, `curl http://localhost:8080/health` should answer `{"message":"ok"}`.

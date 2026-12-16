# beacon

Beacon tells your team about your new pull requests, so you don't have to write the message
yourself.

## What it does

When Claude opens a pull request for you, or when you ask it to announce one, beacon posts a
message in your team's chat on Microsoft Teams. The message goes out under your name and looks
like this:

> Hi everyone,
>
> I have a PR on BIP
>
> **Branch:** BIPW-229-queue-image-watermarking
>
> **Url:** https://bitbucket.org/mburton9/benue-infopedia/pull-requests/193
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

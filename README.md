<div align="center">

# SumUp CLI

Manage your SumUp account from your terminal.

[![Documentation][docs-badge]](https://developer.sumup.com)
[![License](https://img.shields.io/github/license/sumup/sumup-cli)](./LICENSE)

</div>

Use the SumUp CLI to create checkouts, manage card readers, and view your account data.

## Install

Choose one of the following installation methods:

```bash
# Homebrew
brew install sumup/cli/sumup

# mise
mise use -g github:sumup/sumup-cli@latest

# Go
go install github.com/sumup/sumup-cli/cmd/sumup@latest
```

## Set up Your API Key

Set the `SUMUP_API_KEY` environment variable to your SumUp API key:

```bash
export SUMUP_API_KEY="your_api_key"
```

You can also pass a key with `sumup --api-key "your_api_key" <command>`.

Use named profiles to switch between merchants, such as a sandbox merchant and
a live merchant. Set each key in its own environment variable, then save the
variable name and merchant code in a profile.

```bash
sumup auth set sandbox --merchant-code MTEST --api-key-env SUMUP_SANDBOX_API_KEY
sumup auth set live --merchant-code MLIVE --api-key-env SUMUP_LIVE_API_KEY
sumup auth use sandbox
sumup auth status
sumup --profile live merchants get
```

`auth status` shows the selected profile, the credential source, whether a key
is present, and the effective merchant. Use `context get --verify` to check the
merchant's sandbox status through the API. `auth list` shows your saved
profiles, `auth unset` clears the default, and `auth delete <profile>` removes
a profile. Only environment variable names are saved in the config.

`--api-key` and `SUMUP_API_KEY` take precedence over profile credentials. When
you use either override, merchant selection falls back to the flag,
`SUMUP_MERCHANT_CODE`, or the saved context. Unset `SUMUP_API_KEY` to use the
credential and merchant from a profile.

## Find Commands and Options

```bash
sumup --help
sumup readers --help
sumup checkouts create --help
```

Add `--help` to any command to see its options.

Search the installed commands by task, or inspect a command's flags and API endpoint:

```bash
sumup search "refund a payment"
sumup schema transactions refund
```

Both commands work offline and write JSON to stdout.

Search the public SumUp developer documentation by keyword or question:

```bash
sumup docs search "sandbox checkout"
```

No API key is required. Each JSON result includes the page title and URL, with
a matching excerpt in `description`.

## Choose a Merchant

Save a default merchant so you do not need to repeat `--merchant-code`:

```bash
# Choose a merchant interactively
sumup context set

# Save a known merchant code without prompting or calling the API
sumup context set --merchant-code M123

# Show the effective merchant and where it came from
sumup context get

# Look up the merchant through the API and include its sandbox status
sumup --json context get --verify

# Clear the saved merchant
sumup context unset
```

Commands that accept `--merchant-code` use the flag first, then
`SUMUP_MERCHANT_CODE`, the merchant from the active credential profile, and
the saved merchant. Use
`sumup --json context get` to check the selection in scripts. The JSON
`sandbox` field is `null` until verified or if the API omits sandbox status.

## Send API Requests

Use positional arguments for resource IDs and flags for query parameters
and simple request body fields. Repeat a flag to send several values for
an array field. Use `--help` or `sumup schema` to see the available flags.

```bash
sumup checkouts create --merchant-code M123 --checkout-reference order-123 --amount 19.99 --currency EUR
sumup readers create --merchant-code M123 --pairing-code ABCDEF --name "Front counter"
sumup readers checkout create reader_42 --merchant-code M123 --body @reader-checkout.json
sumup tokens create --merchant-code M123 --actions checkout
```

Use a unique checkout reference for each payment. For a SumUp Go reader, use
`readers create-go-checkout` with a unique `client_transaction_id` for each payment.
Reuse that ID when retrying the same payment. Find the request shape with
`sumup schema readers create-go-checkout`.

Use `--body` for a complete JSON payload, including nested fields. It accepts
inline JSON, `@path/to/request.json`, or `@-` (stdin). Use a file or stdin for
sensitive values, such as a reader menu-lock PIN or an affiliate key.
Choose either `--body` or individual body flags. When you supply the complete
body, include its `merchant_code` explicitly where required.

## Preview and Confirm Changes

Add `--dry-run` to validate the CLI inputs and show the request method and URL
without sending it. The preview redacts request bodies, payment instrument
tokens, and email filters. The API validates the request body against its schema
when you send it.

```bash
sumup transactions refund transaction_id --merchant-code M123 --dry-run
```

Deletes, refunds, and reader checkout terminations prompt for confirmation in
an interactive terminal. Pass `--force` when you intend to run one of these
commands in a script.

## Discover Webhook Event Types

List webhook event names from the CLI release's OpenAPI specification. The
command works offline and writes JSON to stdout.

```bash
sumup events types
```

## Test Webhook Events Locally

Print an example from the installed OpenAPI specification. Each invocation
assigns a new event ID and timestamp. The resource is an example, so the command
works offline and creates no payment.

```bash
sumup events trigger checkouts.paid
```

To test a receiver, generate a signing secret in your current shell. Use this
secret only for local testing. Never use a deployed destination's secret.

```bash
export SUMUP_CLI_EVENT_SECRET="$(sumup events generate-secret)"
```

Start your receiver in the same shell with `SUMUP_EVENT_SECRET` set to the
value of `SUMUP_CLI_EVENT_SECRET`. Forward an example to its local URL.

```bash
sumup events trigger checkouts.paid --forward-to http://localhost:8080/events
```

The CLI signs the POST body and sends `X-SumUp-Webhook-Signature` in the same
format as an event destination. A non-2xx response makes the trigger command
fail. Use a sandbox event if your handler needs to fetch the resource.

## Listen to Webhook Events

Use a credential that can read events for the selected merchant. You can listen
without registering an HTTP destination. Start listening before you perform
the action that generates the event.

```bash
sumup events listen --events checkouts.paid
```

Use `--merchant-code M123ABCD` to select a merchant explicitly. Omit `--events`
to receive all event types. To forward live events, set up the local signing
secret and receiver as above.

```bash
sumup events listen --events members.created,members.deleted \
  --forward-to http://localhost:8080/events
```

The CLI prints one JSON object per line. It reports failed local deliveries
without retrying them and continues listening. The stream reconnects after
temporary disconnects and warns about possible gaps. Missed events aren't replayed.

## Use Output in Scripts

API commands write JSON to stdout by default. Plain-text API responses such as
payout CSV are written as received. Responses without a body leave stdout
empty. Diagnostics go to stderr, and failures exit with a nonzero status.

Use `--quiet` to suppress routine notices and success messages, such as a
confirmation for each forwarded event. Results, prompts, warnings, and errors
are still printed.

JSON output is syntax-highlighted in a terminal. Pipes and files receive
plain JSON. Set `NO_COLOR=1` for plain output in a terminal.

```bash
sumup readers list --merchant-code M123 | jq .
sumup --json version
```

Use `--json` for structured output from local commands such as `context get`
and `version`. Existing API command paths still work. For scripts written
against older versions, check the flags shown by `--help` and use `--body`
for fields without flags. Read fields from the API response.
For example, a refund with an empty API response exits successfully with
empty stdout.

## Set up Shell Completion

Run the install command for your shell to save its completion script.

```sh
sumup completion fish --install
sumup completion zsh --install
```

Fish loads the saved script automatically. For zsh, add the printed line to
`.zshrc` after `compinit` and restart your shell.

For Bash, load `bash-completion` and run `source <(sumup completion bash)`.
Run `sumup completion --help` for manual setup examples.

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) for development setup and contribution guidelines.

[docs-badge]: https://img.shields.io/badge/SumUp-documentation-white.svg?logo=data:image/svg+xml;base64,PHN2ZyB3aWR0aD0iMjQiIGhlaWdodD0iMjQiIHZpZXdCb3g9IjAgMCAyNCAyNCIgZmlsbD0ibm9uZSIgY29sb3I9IndoaXRlIiB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciPgogICAgPHBhdGggZD0iTTIyLjI5IDBIMS43Qy43NyAwIDAgLjc3IDAgMS43MVYyMi4zYzAgLjkzLjc3IDEuNyAxLjcxIDEuN0gyMi4zYy45NCAwIDEuNzEtLjc3IDEuNzEtMS43MVYxLjdDMjQgLjc3IDIzLjIzIDAgMjIuMjkgMFptLTcuMjIgMTguMDdhNS42MiA1LjYyIDAgMCAxLTcuNjguMjQuMzYuMzYgMCAwIDEtLjAxLS40OWw3LjQ0LTcuNDRhLjM1LjM1IDAgMCAxIC40OSAwIDUuNiA1LjYgMCAwIDEtLjI0IDcuNjlabTEuNTUtMTEuOS03LjQ0IDcuNDVhLjM1LjM1IDAgMCAxLS41IDAgNS42MSA1LjYxIDAgMCAxIDcuOS03Ljk2bC4wMy4wM2MuMTMuMTMuMTQuMzUuMDEuNDlaIiBmaWxsPSJjdXJyZW50Q29sb3IiLz4KPC9zdmc+

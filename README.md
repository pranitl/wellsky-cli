# wellsky-cli

An intentionally narrow, read-only CLI starter for FirstLight Boston NW's
WellSky Personal Care dashboard. It was generated with
[CLI Printing Press](https://github.com/mvanhorn/cli-printing-press) from the
authenticated dashboard's observed read routes.

## From clone to first query

Prerequisites:

- Go 1.26.5 or newer
- A WellSky Personal Care account that can access the Boston NW dashboard
- Network access to `flhcbostonnwma.clearcareonline.com`

Clone the public repository, build the CLI, and verify the binary:

```bash
git clone https://github.com/pranitl/wellsky-cli.git
cd wellsky-cli
go build -o bin/wellsky-cli ./cmd/wellsky-pp-cli
./bin/wellsky-cli version
```

Run a credential-free preview to confirm the command surface is working:

```bash
./bin/wellsky-cli --json --dry-run analytics receivables by-client
```

The binary is intentionally built locally and is not checked into Git. To
rebuild after pulling updates, run the `go build` command again.

## Safety model

- Only dashboard/search `GET` routes and read-only WellSky report-generation
  requests are included. Report generation uses WellSky's standard form flow;
  it does not create or change a business record.
- The CLI always reads live; it does not write a response cache or SQLite data
  store.
- Authentication can come from the current process environment or an explicit
  `auth login --save` flow. Saved credentials are written as plaintext TOML
  with mode `0600` to the local credentials directory, never to GitHub.
- It intentionally excludes scheduling changes, tasks, payroll, documents,
  and every other mutating surface. Billing, receivables, profitability, and
  care-log commands are report reads only.

## Authentication

Every command can establish a WellSky session with the operator's own
credentials. By default, credentials are used only for the current command.
Use `auth login --save` when you want later commands to reuse them.

```bash
export WELLSKY_USERNAME='your-wellsky-username'
read -r -s -p 'WellSky password: ' WELLSKY_PASSWORD
printf '\n'
printf '%s\n' "$WELLSKY_PASSWORD" | ./bin/wellsky-cli \
  --username "$WELLSKY_USERNAME" --password-stdin auth login --save --json
unset WELLSKY_PASSWORD
```

The successful save response includes the local credentials-file path. The
password is read interactively, piped over standard input, and then removed
from the shell environment. Do not replace this with a password in a
command-line argument. After saving, check availability and run commands
without re-entering credentials:

```bash
./bin/wellsky-cli auth status --json
./bin/wellsky-cli --json dashboard summary
```

To remove the saved username and password:

```bash
./bin/wellsky-cli auth logout
```

For a one-off read without saving, authenticate and query in the same way:

```bash
read -r -s -p 'WellSky password: ' WELLSKY_PASSWORD
printf '\n'
printf '%s\n' "$WELLSKY_PASSWORD" | ./bin/wellsky-cli \
  --username "$WELLSKY_USERNAME" --password-stdin --json dashboard summary
unset WELLSKY_PASSWORD
```

`--password-stdin` prevents the password from appearing in shell history or
process listings. The alternative `WELLSKY_SESSION_COOKIE` is still supported
for a temporary pre-authenticated session; provide only its value through the
current process environment and never commit it.

By default, the saved file lives in the platform data directory. If you
intentionally want it beside this clone, set the ignored data directory before
the save and on future invocations:

```bash
export WELLSKY_DATA_DIR="$PWD/.wellsky-data"
```

That directory is Git-ignored, but its credentials are still plaintext. Use
this only on a machine and filesystem you trust.

Use `--dry-run --json` to preview any report command without signing in or
sending a request.

If `./bin/wellsky-cli` is not convenient, copy it to a directory on `PATH`
under a name such as `wellsky-cli` and invoke that path instead.

## Commands

```text
./bin/wellsky-cli auth login                 Verify first-time credentials
./bin/wellsky-cli auth login --save          Verify and save local credentials
./bin/wellsky-cli auth status                Check credential availability
./bin/wellsky-cli auth logout                Remove saved username/password
./bin/wellsky-cli dashboard summary          Tasks, alert count, and open-shift count
./bin/wellsky-cli dashboard alerts --limit 25
./bin/wellsky-cli open-shifts                Dashboard open-shift list
./bin/wellsky-cli find "John"                Matching client and caregiver names with IDs
./bin/wellsky-cli hours weekly                Completed and scheduled caregiver hours
./bin/wellsky-cli analytics coverage future   Future scheduled hours by client
./bin/wellsky-cli analytics authorizations utilization
./bin/wellsky-cli analytics billing services
./bin/wellsky-cli analytics receivables by-client
./bin/wellsky-cli analytics profitability clients
./bin/wellsky-cli analytics care logs
./bin/wellsky-cli analytics care unsigned-logs
```

`find` is the human-friendly path to IDs: it returns every matching person,
their WellSky ID, and whether they are a client or caregiver. No search result
is retained locally.

The analytics commands are read-only report requests. Each result includes its
WellSky report source and preserves the difference between scheduled,
completed, authorized, billing, receivable, and profit data. Financial
commands summarize by client. Care and billing detail intentionally excludes
addresses, phone numbers, emails, task text, and free-form care-note text.

Useful questions now map directly to commands:

```text
How many caregiver hours were completed this week?     hours weekly
Which clients have the most future scheduled hours?    analytics coverage future
Which authorizations have remaining hours?             analytics authorizations utilization
What receivables are outstanding by client?            analytics receivables by-client
What is bill/pay/profit by client?                      analytics profitability clients
Which billing services need attention?                 analytics billing services
Which care logs are unsigned or incomplete?             analytics care unsigned-logs
```

## Troubleshooting

- `go: go.mod requires go >= 1.26.5`: install a current Go release and rerun
  the build command.
- Authentication errors: confirm the account can sign in to the WellSky site,
  then retry with the password supplied through `--password-stdin`. The CLI
  does not reuse a browser profile. If you used `auth login --save`, check
  `auth status --json` and retry; otherwise the command needs runtime
  credentials.
- Empty report results: check the `--period` value and treat an empty report as
  “no matching rows,” not as proof that a metric is zero.
- Need the available flags or exact command shape: run
  `./bin/wellsky-cli --help` or append `--help` to a command.

All requests are live and read-only. The CLI does not provide commands for
editing schedules, care logs, billing records, clients, caregivers, or other
WellSky data.

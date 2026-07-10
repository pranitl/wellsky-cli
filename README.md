# wellsky-cli

An intentionally narrow, read-only CLI starter for FirstLight Boston NW's
WellSky Personal Care dashboard. It was generated with
[CLI Printing Press](https://github.com/mvanhorn/cli-printing-press) from the
authenticated dashboard's observed read routes.

## Safety model

- Only dashboard/search `GET` routes and read-only WellSky report-generation
  requests are included. Report generation uses WellSky's standard form flow;
  it does not create or change a business record.
- The CLI always reads live; it does not write a response cache or SQLite data
  store.
- It accepts authentication only through the current process environment. It
  does not read browser profiles, write config files, or offer a credential-save
  command.
- It intentionally excludes scheduling changes, tasks, payroll, documents,
  and every other mutating surface. Billing, receivables, profitability, and
  care-log commands are report reads only.

## Build

```bash
go build -o wellsky-cli ./cmd/wellsky-pp-cli
```

## Authentication

Every command can establish a fresh in-memory WellSky session with the
operator's own credentials. Nothing is saved after the command exits.

```bash
printf '%s\n' "$WELLSKY_PASSWORD" | ./wellsky-cli \
  --username "$WELLSKY_USERNAME" --password-stdin auth login
```

For a one-off read, use the same flags on that command:

```bash
printf '%s\n' "$WELLSKY_PASSWORD" | ./wellsky-cli \
  --username "$WELLSKY_USERNAME" --password-stdin dashboard summary
```

`--password-stdin` prevents the password from appearing in shell history or
process listings. The alternative `WELLSKY_SESSION_COOKIE` is still supported
for a temporary pre-authenticated session.

Use `--dry-run --json` to preview any report command without signing in or
sending a request.

## Commands

```text
wellsky-cli auth login                 Verify first-time credentials
wellsky-cli dashboard summary          Tasks, alert count, and open-shift count
wellsky-cli dashboard alerts --limit 25
wellsky-cli open-shifts                Dashboard open-shift list
wellsky-cli find "John"                Matching client and caregiver names with IDs
wellsky-cli hours weekly                Completed and scheduled caregiver hours
wellsky-cli analytics coverage future   Future scheduled hours by client
wellsky-cli analytics authorizations utilization
wellsky-cli analytics billing services
wellsky-cli analytics receivables by-client
wellsky-cli analytics profitability clients
wellsky-cli analytics care logs
wellsky-cli analytics care unsigned-logs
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
How many caregiver hours were completed this week?    hours weekly
Which clients have the most future scheduled hours?   analytics coverage future
Which authorizations have remaining hours?             analytics authorizations utilization
What receivables are outstanding by client?             analytics receivables by-client
What is bill/pay/profit by client?                      analytics profitability clients
Which billing services need attention?                  analytics billing services
Which care logs are unsigned or incomplete?             analytics care unsigned-logs
```

---
name: wellsky-cli
description: Use the WellSky CLI to answer read-only FirstLight Boston NW operational questions about dashboard status, client/caregiver lookup, hours, future coverage, authorizations, billing services, receivables, profitability, and care-log exceptions. Use when a user asks for current WellSky Personal Care operations data, needs a human name resolved to a WellSky ID, or wants a safe report-backed business answer.
---

# WellSky CLI

Use this skill to retrieve live, read-only WellSky Personal Care data. Never
create, edit, cancel, sign, send, or otherwise change a WellSky record.

## Locate the CLI

Use `wellsky-cli` when it is installed on `PATH`. From this repository, build
and invoke the local binary instead:

```bash
go build -o bin/wellsky-cli ./cmd/wellsky-pp-cli
./bin/wellsky-cli --help
```

Use `--json` for automation. Use `--agent` when compact JSON is preferred.

## Authenticate safely

The CLI authenticates for the current command by default. It never saves a
response cache or local database. Credentials may be persisted only through
the explicit `auth login --save` flow in the local plaintext credentials file.

- Pass the username with `--username` or `WELLSKY_USERNAME`.
- Pass the password only through standard input with `--password-stdin`.
- Never put a password or cookie in a command argument, source file, Git
  commit, issue, log, or chat response.
- A temporary `WELLSKY_SESSION_COOKIE` environment value is supported for a
  pre-authenticated session.

Verify a new credential pair without retrieving business data:

```bash
printf '%s\n' "$WELLSKY_PASSWORD" | wellsky-cli \
  --username "$WELLSKY_USERNAME" --password-stdin auth login --save --json
```

After saving, use `wellsky-cli auth status --json` to confirm availability,
run commands without `WELLSKY_*` variables, and use `wellsky-cli auth logout`
to remove the saved username/password. The file is outside the repository by
default, uses private `0600` permissions, and is plaintext by design. Set
`WELLSKY_DATA_DIR` to an ignored directory beside a clone only when that
transportable behavior is intentional.

For a credential-free preview of any report command, use:

```bash
wellsky-cli --json --dry-run analytics receivables by-client
```

## Choose the smallest useful command

| User question | Command |
| --- | --- |
| What needs attention on the dashboard? | `dashboard summary` |
| What current care alerts are there? | `dashboard alerts --limit 25` |
| What open shifts are listed? | `open-shifts` |
| Which person does “John” refer to? | `find "John"` |
| How many caregiver hours were completed or scheduled? | `hours weekly --period current` |
| What hours are scheduled by client next week? | `analytics coverage future` |
| Which authorized hours remain? | `analytics authorizations utilization` |
| What billing-service records need attention? | `analytics billing services` |
| What receivables are outstanding by client? | `analytics receivables by-client` |
| What are bill, pay, and profit by client? | `analytics profitability clients` |
| Which care logs have operational exceptions? | `analytics care logs` or `analytics care unsigned-logs` |

All report commands accept `--period <WellSky-period-value>`; their default is
`current_week` except future coverage, which defaults to `next_week`.

## Resolve people before acting on a name

Use `find` whenever a person is named but no WellSky ID is supplied:

```bash
wellsky-cli --json find "John"
```

Return every match when the name is ambiguous. Include the type and ID in any
follow-up command or answer; never guess which person the user means.

## Interpret results carefully

- Treat scheduled, completed, authorized, billed, receivable, and profit
  figures as separate measures. Do not add or compare them as though they use
  the same definition.
- State the report period and source when presenting a business conclusion.
- Financial questions return client-level aggregates. Billing and care-log
  detail deliberately omits addresses, phone numbers, email addresses, task
  text, and free-form care notes.
- Report no matches as a valid result; do not infer a zero from an unavailable
  report or authentication error.

## Safe execution pattern

For a live request, keep the password on stdin and request JSON:

```bash
printf '%s\n' "$WELLSKY_PASSWORD" | wellsky-cli \
  --username "$WELLSKY_USERNAME" --password-stdin --json \
  analytics profitability clients --period current_week
```

If the command fails, report the command's error without retrying credentials
or probing unsupported endpoints. Inspect `<command> --help` before using an
unfamiliar option.

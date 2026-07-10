# Read-only WellSky operator surface

This local patch narrows the generic Printing Press output for a care-management
dashboard. It adds in-memory two-step login, structured dashboard alerts and
open-shift reads, name-to-ID person search, and business-report questions for
hours, coverage, authorizations, billing, receivables, profitability, and care
exceptions. It removes local-store, credential-persistence, delivery, and
generic learning commands from the root surface, replacing them with the
explicit WellSky-specific `auth login --save` and `auth logout` flow.

Credentials are accepted at runtime via environment variables or
`--password-stdin`. An explicit `auth login --save` may persist the username
and password to the local private credentials file; neither credentials nor
session cookies are ever committed to the repository.
The client makes dashboard/search GETs and WellSky standard-report requests;
the latter are read-only report generation, never business-record writes.
Financial reports are aggregated by client, and billing/care detail omits
contact data and free-form note text. Report `--dry-run` paths return a local
preview and do not authenticate or issue a request.

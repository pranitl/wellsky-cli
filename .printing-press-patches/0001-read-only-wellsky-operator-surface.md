# Read-only WellSky operator surface

This local patch narrows the generic Printing Press output for a care-management
dashboard. It adds in-memory two-step login, structured dashboard alerts and
open-shift reads, name-to-ID person search, and business-report questions for
hours, coverage, authorizations, billing, receivables, profitability, and care
exceptions. It removes local-store, credential-persistence, delivery, and
generic learning commands from the root surface.

Credentials are accepted only at runtime via environment variables or
`--password-stdin`; neither passwords nor session cookies are written to disk.
The client makes dashboard/search GETs and WellSky standard-report requests;
the latter are read-only report generation, never business-record writes.
Financial reports are aggregated by client, and billing/care detail omits
contact data and free-form note text. Report `--dry-run` paths return a local
preview and do not authenticate or issue a request.

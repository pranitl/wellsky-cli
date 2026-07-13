# AGENTS.md — Wellsky Printed CLI

This is generated `wellsky-pp-cli` output from [CLI Printing Press](https://github.com/mvanhorn/cli-printing-press). Prefer systemic fixes upstream; keep a local generated-tree patch narrow, justified, and durable across reprints.

## Runtime-first work

- Start unfamiliar work with `wellsky-pp-cli doctor --json` and `wellsky-pp-cli agent-context --pretty`.
- Discover the current command surface through `wellsky-pp-cli which "<capability>" --json` and `wellsky-pp-cli <command> --help`; do not rely on copied command lists.
- Use `--agent` for structured, non-interactive CLI automation. Before a potentially mutating remote command, inspect help and prefer its dry-run mode when available.
- Use `--yes --no-input` only after the target, arguments, and side effects are clear.

## Learning loop

- Use `recall` when a previous local learning is likely to save material discovery work. Treat candidates as hypotheses that need their documented trial-and-confirm sequence.
- Local learning writes (`teach`, confirmations, playbook changes) are optional workflow state, not an unconditional background action. Do not teach queries containing personal or customer identifiers, and ask before enabling sustained learning for a task.
- Use `--no-learn` or `WELLSKY_NO_LEARN=true` when deterministic behavior matters.

## Generated-tree and release rules

- Do not hand-bump `CHANGELOG.md`, `.printing-press-release.json`, or version declarations for release bookkeeping; the library workflow owns release stamping.
- Record intentional local generated-code changes in `.printing-press-patches/` so a reprint preserves the rationale.
- Do not publish, deploy, commit, or make remote changes without explicit user authorization. Keep detailed install, auth, and learning-loop reference material in `README.md` and `SKILL.md`.

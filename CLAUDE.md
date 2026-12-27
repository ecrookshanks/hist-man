# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

`hist-man` is a Cobra-based CLI for viewing, sizing and searching the current user's bash/zsh history file. It is a playground for learning Go and Cobra conventions.

## Commands

```
go run hist-man.go <size|show|search> [flags]   # easiest way to run
make build                                      # builds ./bin/hist-man
go test ./...                                   # all tests
go test ./hist -run Test_simpleEntries          # single test
go vet ./...                                    # no other linter is configured
```

`make run` passes no arguments, so it only prints the root help. The Makefile has no test target.

## Architecture

`hist-man.go` → `cmd` (Cobra commands, flags, all result output) → `hist` (find and parse the history file) → `shell` (detect the user's login shell).

- **Every command goes through `hist.GetBashFileStats()`**, which reads the whole file once and returns a `HistResult` with all lines, the unique and duplicate lists, and per-command counts. Commands only select and print fields from it, so new derived data belongs in `readFileLineByLine`/`HistResult`, not in `cmd`.
- **"Unique" means the entry occurs exactly once**, not the de-duplicated set: on its second occurrence an entry moves from `UniqueVals` to `DupVals`. `DupVals` lists each repeated entry once. `DupCounts` holds counts for *all* entries, including those that occur once.
- **File selection**: `shell.GetCurrentUserDefaultShell()` looks up the user in `/etc/passwd`, falling back to zsh on macOS and bash on Linux when the user isn't listed. Windows always returns `"bash-windows"`. A shell containing "bash" maps to `~/.bash_history`; anything else maps to `~/.zsh_history`. `$SHELL` and `$HISTFILE` are not consulted.
- **zsh extended format** (`: 1797610109:0;cmd`) is stripped during parsing, before counting, so entries that differ only in timestamp count as duplicates. The two TODO comments in `readFileLineByLine` about this are stale.
- `main` and `hist` print diagnostics (OS, user, shell) to stdout ahead of the command's results.

Flag handling differs between commands: `show` uses the `CreateShowCmd()` constructor with a `ShowOptions` struct, while `size` and `search` use package-level flag variables. Those variables share the `cmd` package namespace, so names must not collide (e.g. `showAll` belongs to `search`).

## Tests

`hist.TestHistory(fileName)` is not a test. It is an exported helper in `history.go` that parses an arbitrary file, bypassing user/shell detection, and it discards the read error, so a wrong path yields an empty result. Parser tests call it with fixtures in `test_files/` and assert exact line counts, so editing a fixture means updating the assertions.

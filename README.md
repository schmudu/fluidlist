# fluidlist

A command-line todo list with multiple lists and kanban statuses.

## Build

```
go build -o fl
```

Run the tests with `go test ./...`.

## Quick start

```
fl init                                # create the workspace in ~/.fluidlist
fl add -s "Write report" -k todo       # add an item to the current list
fl ls -k                               # list items with their status
fl edit 1a2b3c -k in-progress          # change an item's status
fl rm 1a2b3c                           # remove an item
```

Items are identified by their hash, shown by `fl ls`. Any unique prefix of 4 or
more characters works.

## Commands

### Items

| Command | Description |
| --- | --- |
| `fl add -s <summary> [-d <date>] [-k <status>]` | Add an item to the current list. |
| `fl edit <hash> [-s <summary>] [-d <date>] [-k <status>]` | Change an item's summary, date or status. |
| `fl ls [flags]` | List the items in the current list, newest first. |
| `fl rm <hash> [<hash>...]` | Remove items from the current list. |

`fl add` and `fl edit` flags:

| Flag | Description |
| --- | --- |
| `-s`, `--summary` | Item summary. Required for `add`; must be a single line. |
| `-d`, `--date` | Item date as `YYYY-MM-DD`, `YYYYMMDD` or `YYYY/MM/DD`. Defaults to today for `add`. |
| `-k`, `--kanban-status` | `todo`, `in-progress` or `done`. Defaults to `done` for `add`. |

`fl ls` flags:

| Flag | Description |
| --- | --- |
| `-d`, `--date` | Show each item's date. |
| `-k`, `--kanban-status` | Show each item's kanban status. |
| `-f`, `--full-hash` | Show the full 64-character hash instead of the first 10 characters. |
| `-a`, `--all` | Show the date, status and full hash. |
| `-s`, `--simple` | Show only the summaries. Cannot be combined with the flags above. |
| `-o`, `--output` | Output as `json` or `yaml` instead of text. |

### Lists

| Command | Description |
| --- | --- |
| `fl list` | Show all lists; the current one is marked with `*`. |
| `fl list add <name>` | Create an empty list. |
| `fl list use <name>` | Switch the current list. |
| `fl list rename <old-name> <new-name>` | Rename a list. |
| `fl list delete <name>` | Delete a list and all its items. The current list cannot be deleted. |

List names may contain letters, numbers, `-` and `_`.

### Workspace

`fl init` creates the workspace in `~/.fluidlist` with a list named `default`.
Running it again is safe: it only recreates missing files and folders.

## Exit status

Commands exit with status 0 on success and 1 on failure, with the error printed
to stderr. `fl rm` with several hashes removes the ones it can and exits with 1 if
any were skipped.

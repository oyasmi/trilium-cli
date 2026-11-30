<div align="center">

# trilium

**Command-line interface for [Trilium Notes](https://github.com/TriliumNext/Trilium) — built for AI agents, effortless for humans.**

[![Release](https://img.shields.io/github/v/release/oyasmi/trilium-cli?style=flat-square)](https://github.com/oyasmi/trilium-cli/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/oyasmi/trilium-cli/ci.yml?branch=master&label=CI&style=flat-square)](https://github.com/oyasmi/trilium-cli/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/github/go-mod/go-version/oyasmi/trilium-cli?style=flat-square)](go.mod)
[![License](https://img.shields.io/github/license/oyasmi/trilium-cli?style=flat-square)](LICENSE)

**English** | [简体中文](README.zh-CN.md)

[Features](#features) · [Installation](#installation) · [Configuration](#configuration) · [Quick Start](#quick-start) · [Everyday Workflows](#everyday-workflows) · [AI Agents](#ai-agents-and-automation) · [Reference](#reference) · [Troubleshooting](#troubleshooting)

</div>

---

`trilium` connects to your Trilium Notes server through its official [ETAPI](https://docs.triliumnotes.org/user-guide/advanced-usage/etapi), letting you search, read, edit, and organize your knowledge base from a terminal, a shell script, or an AI coding agent.

```console
$ trilium search '#status=todo' --in N2lwDR1ByORY
2CgAMHEAjVXT	text	Budget review
OaVTKVwlYbCb	text	Launch checklist

$ trilium edit 2CgAMHEAjVXT --old "<p>Q3 budget approved.</p>" --new "<p>Q3 budget approved (final).</p>"
edited 2CgAMHEAjVXT 1 replacement: 26 → 34 bytes

$ trilium attr 2CgAMHEAjVXT '#status=done'
set #status=done on 2CgAMHEAjVXT

$ trilium append @today "<p>Finalized Q3 budget review.</p>"
appended HN04PrpcQg3H (@today) +34 bytes: 58 → 92 bytes
```

## Features

- **Designed for AI agents and low token usage** — Short, deterministic, line-oriented output: one tab-separated row per note (ID first) and one confirmation line per write. Typical `get -m` output is ~75% smaller than raw ETAPI JSON, and `ls -d 2` is ~93% smaller. Ships with a ready-to-use [Agent Skill](skills/trilium/) and `--json` (JSON Lines) for scripts.
- **Exact, lossless content** — Reads and writes HTML, code, and binary files byte for byte. `trilium` never silently reformats or rewrites your notes.
- **Complete ETAPI coverage** — Full support for notes, tree operations (moves and clones), labels and relations, attachments, revisions, journal shortcuts, recent history, undelete, Markdown/ZIP import and export, and server backups.
- **Safe by default** — Refuses to move or clone a note into its own subtree, refuses to accidentally remove a note's last placement, blocks `create --id` overwrites, guards system notes (`root` / `_…`) unless `--force` is passed, runs `edit` replacements all-or-nothing, clearly reports partial failures, and supports soft-delete recovery via `undelete`.
- **Single zero-dependency binary** — Prebuilt for macOS, Linux, and Windows (`amd64` & `arm64`). No runtime, no config file — just two environment variables.

## Installation

### Option 1: Install or update with an AI agent (Recommended)

Paste the prompt below into **Claude Code**, **Codex**, or another coding agent. It downloads the latest release, verifies the SHA-256 checksum, and installs (or updates) both the `trilium` binary and its bundled [Agent Skill](skills/trilium/). Run it again anytime to upgrade.

<details>
<summary><strong>Click to reveal the copy-paste install / update prompt</strong></summary>

```text
Install or update the `trilium` CLI (https://github.com/oyasmi/trilium-cli) and its agent skill on this machine. Work step by step, and tell me what you did at the end.

1. Check the current state: run `trilium --version` (note the version and, if it exists, where the binary lives: `command -v trilium`, or `where trilium` on Windows). Also look for an existing skill folder named `trilium` in your own skills directory.
2. Find the latest release: GET https://api.github.com/repos/oyasmi/trilium-cli/releases/latest and read `tag_name` (e.g. v0.1.2; the binary prints it without the "v": `trilium 0.1.2 (commit …)`). If the installed binary already reports that version, skip step 5 but still do the rest: the skill may be outdated or missing.
3. Pick the asset for this OS and CPU: `trilium_<version without v>_<os>_<arch>.tar.gz` with os = darwin | linux and arch = amd64 | arm64, or `…_windows_<arch>.zip` on Windows. Download it and `checksums.txt` from the same release into a new temporary directory, and verify the SHA-256 of the archive against checksums.txt. Stop if it doesn't match.
4. Unpack the archive. It contains the `trilium` binary (`trilium.exe` on Windows), and the skill in `skills/trilium/`.
5. Install the binary:
   - Updating: replace the existing binary at the same path.
   - New install: use `~/.local/bin` (create it if needed), or `%LOCALAPPDATA%\Programs\trilium` on Windows. If that directory isn't on PATH, tell me the exact line to add to my shell profile; don't edit the profile yourself.
   - On macOS, if the binary is blocked as downloaded from the internet, run `xattr -d com.apple.quarantine <path>`.
   - Ask me before using sudo or writing outside my home directory.
6. Install the skill: copy the whole `skills/trilium` folder into the skills directory of the agent you are (Claude Code: `~/.claude/skills/trilium`; Codex: `~/.codex/skills/trilium`; other agents: your equivalent, or ask me). If a `trilium` skill folder already exists, compare it with the new one; if they differ, replace the old folder entirely (no stale reference files may remain), otherwise leave it.
7. Verify: `trilium --version` must print the new version. If TRILIUM_URL and TRILIUM_ETAPI_TOKEN are set, also run `trilium info` and check it shows `auth:    ok`. If they aren't set, tell me how to set them: in Trilium, open Options → ETAPI, create a token, then `export TRILIUM_URL=<my Trilium address>` and `export TRILIUM_ETAPI_TOKEN=<token>`. Never print a token, and don't write it to any file unless I ask.
8. Remove the temporary directory and report: binary old → new version (or "already up to date"), skill installed / updated / unchanged, both paths, and anything I still need to do.
```

</details>

### Option 2: Download a prebuilt binary

Download the archive for your platform from the [Releases page](https://github.com/oyasmi/trilium-cli/releases), unpack it, and move `trilium` (`trilium.exe` on Windows) into a directory on your `PATH` (such as `~/.local/bin` or `/usr/local/bin`).

| Platform | Architecture | Archive |
| --- | --- | --- |
| **macOS** | Apple Silicon (`arm64`) / Intel (`amd64`) | `trilium_<version>_darwin_<arch>.tar.gz` |
| **Linux** | x86_64 (`amd64`) / ARM64 (`arm64`) | `trilium_<version>_linux_<arch>.tar.gz` |
| **Windows** | x86_64 (`amd64`) / ARM64 (`arm64`) | `trilium_<version>_windows_<arch>.zip` |

Each archive includes the binary, documentation, and the AI agent skill in `skills/trilium/`. You can verify downloads with `checksums.txt` from the same release.

> [!NOTE]
> On macOS, if Gatekeeper blocks the downloaded binary, clear the quarantine attribute with:
> `xattr -d com.apple.quarantine "$(command -v trilium)"`

### Option 3: Install with Go

Requires **Go 1.27** or newer:

```bash
go install github.com/oyasmi/trilium-cli/cmd/trilium@latest
```

*(If you also want the AI agent skill, copy [`skills/trilium/`](skills/trilium/) from this repository.)*

## Configuration

Connect `trilium` to your server in 3 steps:

1. **Create an ETAPI token** — In Trilium, open **Options → ETAPI**, click **Create new ETAPI token**, and copy the generated token.
2. **Export the environment variables** — Add these to your shell profile (`~/.bashrc`, `~/.zshrc`, or PowerShell profile) to persist them:

   **macOS / Linux (Bash, Zsh)**
   ```bash
   export TRILIUM_URL="https://notes.example.com"   # the URL you open Trilium with
   export TRILIUM_ETAPI_TOKEN="<your-token>"
   ```

   **Windows (PowerShell)**
   ```powershell
   $env:TRILIUM_URL = "https://notes.example.com"
   $env:TRILIUM_ETAPI_TOKEN = "<your-token>"
   ```

3. **Verify the connection**:

   ```console
   $ trilium info
   server:  https://notes.example.com (Trilium 0.106.1)
   auth:    ok
   notes:   424 active, 160 deleted
   inbox:   tA1b2C3d "Inbox"
   agent:   (not set)
   ```

### Environment Variables

| Variable | Required | Description |
| --- | --- | --- |
| `TRILIUM_URL` | Yes | Base URL of your Trilium server (trailing `/` or `/etapi` is handled automatically). |
| `TRILIUM_ETAPI_TOKEN` | Yes | ETAPI token created in Trilium under **Options → ETAPI**. |
| `TRILIUM_AGENT` | No | Optional agent identifier. Automatically tags every note created by this CLI with `#agent=<name>`. |

> [!TIP]
> Without `-p <parent>`, `trilium create` places new notes in `@inbox` — the note labelled `#inbox`. If no note has `#inbox`, it falls back to today's journal note and warns you. Run `trilium info` to check your current inbox, or create one with `trilium create Inbox -p root -a '#inbox'`.

## Quick Start

A 30-second tour of the core loop — find, read, create, journal, and browse:

```console
# 1. Search inside a project subtree
$ trilium search budget --in N2lwDR1ByORY
2CgAMHEAjVXT	text	Budget review

# 2. Inspect a note (metadata + raw content)
$ trilium get 2CgAMHEAjVXT
---
id: 2CgAMHEAjVXT
title: Budget review
type: text (text/html)
parents: N2lwDR1ByORY
attrs: #status=todo
children: 0
attachments: 0
created: 2026-10-25 18:42
modified: 2026-10-25 18:42
---
<p>Q3 budget approved.</p>

# 3. Create a note under a parent
$ trilium create "Supplier call" "<p>Delivery moved to Friday.</p>" -p N2lwDR1ByORY
created J7UZ1SubYZw6 text "Supplier call" in N2lwDR1ByORY

# 4. Append a quick entry to today's journal
$ trilium append @today "<p>Called the supplier.</p>"
appended HN04PrpcQg3H (@today) +27 bytes: 58 → 85 bytes

# 5. List children of a note
$ trilium ls N2lwDR1ByORY
2CgAMHEAjVXT	text	Budget review
OaVTKVwlYbCb	text	Launch checklist
J7UZ1SubYZw6	text	Supplier call
```

Run `trilium help` for all commands, `trilium help <command>` for flags and examples, and `trilium help search` for a built-in search syntax cheat sheet.

## Everyday Workflows

### Search and Browse

Uses Trilium's native search syntax (run `trilium help search` for a complete cheat sheet):

```bash
trilium search meeting notes
trilium search '#status=todo' --in <project> --sort dateModified --desc
trilium search 'note.title="report.pdf"'       # quote values containing "." or "-"
trilium ls <project> -d 2                      # tree view, 2 levels deep
```

### Read Notes

Read multiple notes in one call, get plain text for quick scanning, or extract exact raw bytes:

```bash
trilium get <id1> <id2>                        # read several notes at once
trilium get <id> --text                        # readable plain-text view
trilium get <id> -m                            # metadata header only
trilium get <id> -c > page.html                # exact raw content only
trilium get <image-id> -o photo.png            # save binary notes to a file
```

### Create and Write

Text notes store HTML. For longer content or anything with special shell characters, read from a file with `-f` (or `-f -` for stdin):

```bash
trilium create "Release plan" -f plan.html -p <parent>
trilium create -f script.py -p <parent>        # auto-detects code note & mime from extension
trilium append <id> "<p>One more thing.</p>"   # append to end (--top to prepend)
trilium put <id> -f page.html                  # replace entire content
```

### Surgical Edits

`edit` performs exact byte matching on the stored content. All `--old`/`--new` pairs apply atomically — if any match fails or is ambiguous, nothing is written:

```console
$ trilium edit 2CgAMHEAjVXT \
    --old "<p>Q3 budget approved.</p>" \
    --new "<p>Q3 budget approved (final).</p>"
edited 2CgAMHEAjVXT 1 replacement: 26 → 34 bytes
```

### Organize with Labels, Relations, Moves, and Clones

```console
$ trilium attr 2CgAMHEAjVXT '#status=done' '~seeAlso=J7UZ1SubYZw6'
set #status=done on 2CgAMHEAjVXT
set ~seeAlso=J7UZ1SubYZw6 on 2CgAMHEAjVXT

$ trilium mv OaVTKVwlYbCb 1DKciU1K11Yy
moved OaVTKVwlYbCb "Launch checklist": N2lwDR1ByORY → 1DKciU1K11Yy

$ trilium branch add OaVTKVwlYbCb N2lwDR1ByORY
cloned OaVTKVwlYbCb into N2lwDR1ByORY (branch N2lwDR1ByORY_OaVTKVwlYbCb)
```

### Attachments and Images

Upload an attachment and paste the printed `embed:` snippet directly into a text note:

```console
$ trilium att add 2CgAMHEAjVXT -f chart.png
added attachment ldExtmPZnwBR to 2CgAMHEAjVXT: "chart.png" image/png 69 bytes
embed: <img src="api/attachments/ldExtmPZnwBR/image/chart.png">
```

### Journal Notes

Use `@` date shortcuts anywhere a note is accepted:

```bash
trilium append @today -f entry.html
trilium get @yesterday --text
trilium ls @2026-10                            # list all day notes in a month
```

### Markdown Import and Subtree Export

Let Trilium convert Markdown into a rich text note, or export any subtree as a ZIP archive:

```console
$ trilium import N2lwDR1ByORY plan.md
imported 2EfMSwP15Bnb "plan" into N2lwDR1ByORY

$ trilium export N2lwDR1ByORY -o project-backup.zip --format markdown
```

### History, Revisions, and Recovery

Deleted notes aren't gone immediately — find them in `history` and restore them with `undelete`:

```bash
trilium history -n 20
trilium undelete <id>
trilium rev ls <id>                            # list saved revisions
trilium rev add <id>                           # snapshot a revision before big edits
```

## AI Agents and Automation

### Bundled Agent Skill

This repository includes a dedicated skill in [`skills/trilium/`](skills/trilium/) covering Trilium's data model, HTML conventions, search syntax, Boxicons note icons, safe editing patterns, and common pitfalls (`SKILL.md` + `references/`).

- **Claude Code** — Copy to `~/.claude/skills/trilium` (global) or `.claude/skills/trilium` (project-local):
  ```bash
  cp -r skills/trilium ~/.claude/skills/
  ```
- **Codex** — Copy to `~/.codex/skills/trilium`:
  ```bash
  cp -r skills/trilium ~/.codex/skills/
  ```
- **Other agents** — Include [`skills/trilium/SKILL.md`](skills/trilium/SKILL.md) in the agent's instructions and expose [`skills/trilium/references/`](skills/trilium/references/) for on-demand reading.

### Token Efficiency

Compared to calling Trilium's raw ETAPI directly, `trilium` drastically cuts context window usage (measured against Trilium 0.106.1; full details in [docs/token-audit.md](docs/token-audit.md)):

| Scenario | `trilium` output | Raw ETAPI response | Reduction |
| --- | ---: | ---: | ---: |
| `get -m` (note with 3 attributes) | 242 B | 1,022 B | **76% smaller** |
| `search` (per row, excluding title) | 19 B | 640 B | **97% smaller** |
| `ls -d 2` (52 nodes) | 2,386 B | 35,857 B | **93% smaller** |

### Multi-Agent Attribution and Concurrency

- **Track which agent wrote what** — Set `TRILIUM_AGENT=<name>` per agent. Every note it creates automatically receives `#agent=<name>`, making audits effortless:
  ```bash
  trilium search '#agent="claude-1"'
  ```
- **Machine-readable output** — Add `--json` to any command to output JSON Lines using ETAPI field names, ideal for `jq` pipelines and scripts.

> [!IMPORTANT]
> **One writer per note.** Trilium's ETAPI has no conditional write / ETag check, so two agents modifying the same note simultaneously can overwrite each other's changes. Assign separate notes per agent (for shared logs, create one note per entry).

## Reference

### Note Shortcuts

Anywhere a `<note>` argument is expected, you can pass a note ID, `root`, or one of these shortcuts:

| Shortcut | Resolves to |
| --- | --- |
| `@inbox` | The note labelled `#inbox` (falls back to today's journal note, then `root`) |
| `@today` `@yesterday` `@tomorrow` | Journal note for that day |
| `@2026-10-25` | Journal note for a specific date (`YYYY-MM-DD`) |
| `@2026-W43` | Week note (requires `#enableWeekNote` on the calendar root) |
| `@2026-10` / `@2026` | Month / year note |

Calendar shortcuts automatically create missing journal notes (matching Trilium's own behavior) using your local time zone.

### Commands

| Category | Command | Description |
| --- | --- | --- |
| **Everyday** | `search <query...>` | Search notes using Trilium's search syntax |
| | `ls [note]` | List child notes (`-d` for depth, `-l` for details) |
| | `get <note>...` | Read metadata and content (`--text`, `-c`, `-m`, `-o`) |
| | `create <title> [content]` | Create a note (defaults to parent `@inbox`) |
| | `append <note> [content]` | Append (or `--top` prepend) content to a note |
| | `edit <note>` | Exact, all-or-nothing search-and-replace on stored content |
| | `put <note> [content]` | Replace a note's entire content |
| | `rm <note>...` | Delete notes (`-r` when a note has children) |
| **Organize** | `update <note>` | Update title, note type, or MIME type |
| | `attr <note> [ops...]` | List or modify `#labels` and `~relations` |
| | `mv <note> <new-parent>` | Move a note to another parent (`--from` for clones) |
| | `branch <ls\|add\|set\|rm>` | Manage tree placements and clones |
| | `att <ls\|get\|add\|put\|update\|rm>` | Manage note attachments |
| | `rev <ls\|get\|add>` | List, read, and snapshot note revisions |
| **More** | `history` | Show recently created, modified, and deleted notes |
| | `undelete <noteId>` | Restore a deleted note and its subtree |
| | `import <parent> <file>` | Import a `.md` file or `.zip` export |
| | `export <note>` | Export a note and its subtree as a `.zip` archive |
| | `backup [name]` | Trigger a database backup on the server |
| | `info` | Verify connectivity, auth, note counts, and inbox |
| | `version` / `help` | Show CLI version or detailed command / search help |

### Exit Codes

| Code | Meaning |
| :---: | --- |
| `0` | Success (including empty search/list results) |
| `1` | Operation, API, or network failure (e.g. `edit` found no match) |
| `2` | Invalid usage, bad flags, or missing configuration |
| `3` | Resource not found (`*_NOT_FOUND`) |

## Troubleshooting

| Symptom | Cause & Fix |
| --- | --- |
| `TRILIUM_URL is not set` / `TRILIUM_ETAPI_TOKEN is not set` | Export both variables (see [Configuration](#configuration)). Both `https://notes.example.com` and `https://notes.example.com/etapi` work. |
| `could not reach TRILIUM_URL` | Check the server URL, network/VPN connectivity, and that Trilium is running. |
| `Not authenticated [NOT_AUTHENTICATED]` | The token is invalid or revoked. Generate a new one in Trilium under **Options → ETAPI**. |
| `search` finds nothing | Quote values containing `.` or `-` (e.g. `note.title="hello.py"`, `#date="2026-10-25"`), and single-quote the whole query for your shell: `trilium search '#status=todo'`. |
| Text shows up as one long line | Text notes store HTML. Wrap paragraphs in `<p>…</p>`, use a code note for plain text, or run `trilium import <parent> file.md` to convert Markdown. |
| Text starting with `-` fails as an unknown flag | Put `--` before the argument (e.g. `trilium append <id> -- "- item"`), or pass content via `-f FILE`. |
| Cannot read or edit a protected note | Protected (encrypted) notes are inaccessible through Trilium's ETAPI by design. |

## Compatibility

Tested against **Trilium (TriliumNext) 0.106.1**. Older Trilium versions may lack newer ETAPI endpoints (`undelete`, `history`, revision listings, week notes, or note count metrics); all other commands continue to work normally.

## Contributing

Issues and pull requests are welcome! See [docs/design.md](docs/design.md) *(in Chinese)* for the architecture and design rationale.

```bash
make build      # compile ./trilium
make test       # run go vet + unit and command tests
make lint       # run golangci-lint
make e2e        # run end-to-end tests against a live server (writes only inside a temporary sandbox note)
make tokens     # run the token-size audit (docs/token-audit.md)
```

## License

Licensed under the [Apache License 2.0](LICENSE).

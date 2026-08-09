# pmon — Process Monitor with actions (Go) 📊

> `htop`, but **with actions** — watch processes live in a TUI and **kill or re-prioritise (renice)** them straight from the interface.

**Area:** ⚙️ Low level / Systems · **Language:** Go · **Platforms:** macOS and Linux

---

```
CPU  16.5%       ▁▁▁▂  MEM  69.2%       ▅▅▅▅ (16.6 GiB / 24.0 GiB)
      PID USER        CPU% ↓    MEM% COMMAND
>   64866 afonsopm      22.4     3.7 /Applications/Zen.app/.../plugin-container
      505 afonsopm      21.2     0.7 /Applications/iTerm.app/Contents/MacOS/iTerm2
      573 afonsopm      20.9     1.4 /Applications/Zen.app/.../Zen GPU Helper
      485 afonsopm      14.8     3.6 /Applications/Zen.app/Contents/MacOS/zen
    76746 afonsopm      12.6     0.1 /System/Library/Frameworks/AddressBook.framework/...
    53703 afonsopm       9.5     2.5 python
393 processes
↑ ↓/j navigate  •  k SIGTERM K SIGKILL r renice  •  c/m/p/n/u sort  •  / search  •  q quit
```

## Running it

```sh
go run ./cmd/pmon
```

Or build it:

```sh
go build -o pmon ./cmd/pmon && ./pmon
```

Requires Go 1.22+. No privileges are needed to *watch* processes. Acting on
processes owned by other users may require `sudo` — the application tells you
when the system refuses.

## Keys

| Key | Action |
|---|---|
| `↑` / `↓` `j` | Move the selection |
| `pgup` `pgdn` `home` `end` | Jump |
| `c` `m` `p` `n` `u` | Sort by CPU, memory, PID, name, user |
| same key again | Reverse the sort direction |
| `/` | Search (filters name, command and user) |
| `k` | **SIGTERM** the selected process |
| `K` | **SIGKILL** the selected process |
| `r` | **Renice** — change the priority |
| `q` `ctrl+c` | Quit |

No destructive action happens without a confirmation dialog. `k` is reserved for
SIGTERM, so moving up the list is done with `↑`.

## What it does

- Lists processes live with a 1-second refresh — PID, user, %CPU, %MEM and command.
- Sorts by any column, in either direction, applied immediately.
- Filters by text as you type, without pausing the refresh.
- **Kills** processes with SIGTERM or SIGKILL, and **reprioritises** them with renice, always behind a confirmation.
- Shows system-wide CPU and memory at the top, with sparklines of the recent history.

`%CPU` is computed as a **delta** between consecutive snapshots rather than the
cumulative average since the process started — which is why the numbers match
what is actually burning CPU right now. The first snapshot shows zeros, because
there is no interval to compare against yet.

## Architecture

```
cmd/pmon            starts the Bubble Tea program
internal/proc       collects OS state via gopsutil; %CPU by delta
internal/actions    signals and priorities via syscalls, behind an interface
internal/view       sorting and filtering — pure functions, no I/O
internal/ui         the Bubble Tea model: table, modes, dialogs
internal/sparkline  ring buffer and rendering with ▁▂▃▄▅▆▇█
```

Two decisions shaped everything else:

**The selection follows the PID, not the row.** With the list reordering every
second, following the index would make the selection jump to a different
process. It follows the PID instead — but only once you have moved the cursor,
otherwise startup would pin it to whichever process happened to sort first in
the initial snapshot (where everything reads zero CPU) and drag the view away
from the top.

**The target PID is captured when the dialog opens.** If the list reorders
between pressing `k` and confirming, the signal still goes to the process you
picked. That is the difference between killing what you meant to kill and
killing whatever moved into that row.

**On macOS**, `PPID`, user, nice and status come from a single batched `ps` call
rather than one subprocess per PID. Collecting 400 processes takes ~35 ms, well
inside the 1 s refresh budget.

## Tests

```sh
go test ./...
```

No test sends real signals or changes the priority of real processes: the
syscalls sit behind an interface and the tests run against a fake.

## Demo GIF

Not recorded yet. With [`vhs`](https://github.com/charmbracelet/vhs) installed:

```sh
brew install vhs
vhs demo.tape
```

`demo.tape` is in the repository and produces `demo.gif`.

## Site

The product site lives in `web/` — Next.js with a static export. See `web/README.md`.

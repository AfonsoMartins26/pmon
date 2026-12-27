# pmon

**A terminal process monitor that lets you act on what you see.** Watch every
process live, then kill it or change its priority without leaving the table.

Written in Go with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and
[gopsutil](https://github.com/shirou/gopsutil). Runs on macOS and Linux.

```
CPU  37.0% ▁▂▃▂▃▅▆▅▄▃  MEM  62.3% ▅▅▅▅▅▅▅▅▅▅ (9.7 GiB / 16.0 GiB)
      PID USER        CPU% ↓    MEM% COMMAND
>    4821 dev           98.7     4.2 node ./scripts/watch.js --poll
     3310 dev           21.4     6.8 /usr/local/bin/gopls -mode=stdio
      911 dev            6.3     1.1 postgres: checkpointer
     2075 dev            5.9     2.6 ffmpeg -i talk.mov talk.mp4
      388 root           0.8     0.2 /usr/libexec/trustd
        1 root           0.3     0.1 /sbin/launchd
6 processes
↑ ↓/j navigate  •  k SIGTERM K SIGKILL r renice  •  c/m/p/n/u sort  •  / search  •  q quit
```

Press `k` and pmon shows exactly what is about to be signalled before anything
happens:

```
╭──────────────────────────────────────────────╮
│ Confirm SIGTERM                              │
│ PID: 4821  User: dev                         │
│ Command: node ./scripts/watch.js --poll      │
│ s/y/Enter confirms • Esc/n/other key cancels │
╰──────────────────────────────────────────────╯
```

## Features

- **Live table** of PID, user, CPU, memory and command, refreshed every second.
- **Kill** with SIGTERM or SIGKILL, and **renice**, always behind a dialog.
- **Sort** by any column, in either direction.
- **Search** by name, command or user, filtering as you type.
- **System CPU and memory** in the header, with sparklines of recent history.
- **Current CPU usage**, measured between refreshes rather than averaged over
  the life of the process.

## Install

Requires Go 1.26.5 or newer.

```sh
go install github.com/AfonsoMartins26/pmon/cmd/pmon@latest
```

Or build it from source:

```sh
git clone https://github.com/AfonsoMartins26/pmon.git
cd pmon
go build -o pmon ./cmd/pmon
./pmon
```

Watching processes needs no special privileges. Acting on another user's
process, or raising a priority (a lower nice value), usually needs `sudo`; pmon
tells you when the system refuses.

## Keys

| Key | Action |
|---|---|
| `↑` / `↓` or `j` | Move the selection |
| `pgup` / `pgdn` | Move by a page |
| `home` / `end` | Jump to the first or last process |
| `c` `m` `p` `n` `u` | Sort by CPU, memory, PID, name or user; press again to reverse |
| `/` | Search: `enter` keeps the filter, `esc` clears it |
| `k` | Send **SIGTERM** |
| `K` | Send **SIGKILL** |
| `r` | **Renice**, from -20 (highest priority) to 19 (lowest) |
| `q` or `ctrl+c` | Quit |

`k` means kill, not up as in Vim. Use `↑` to move up the list.

## How it works

```
cmd/pmon            entry point
internal/proc       collects processes and system totals
internal/actions    sends signals and changes priorities
internal/view       sorts and filters; pure functions, no I/O
internal/ui         Bubble Tea model: table, search, dialogs
internal/sparkline  ring buffer and ▁▂▃▄▅▆▇█ rendering
```

**The selection follows the process, not the row.** The list can reorder every
second, so once you move the cursor it stays on the same PID wherever that
process ends up.

**The target is fixed when the dialog opens.** If the list reorders between
pressing `k` and confirming, the signal still goes to the process you picked.

**CPU is a delta.** Each value is the CPU time used since the previous refresh,
where 100% is one full core. The first refresh reads zero because there is
nothing to compare it with yet.

**One `ps` call on macOS.** Parent PID, user, nice value and status come from a
single batched call instead of one subprocess per process. A full scan of about
640 processes takes around 70 ms on an Apple Silicon Mac.

## Development

```sh
go test ./...
go vet ./...
```

The tests never signal or renice a real process: the system calls sit behind an
interface, and the tests use a fake.

`demo.tape` is a [vhs](https://github.com/charmbracelet/vhs) script that records
a demo to `demo.gif`. The recording shows the processes running on your machine.

The project site is in [`web/`](web/README.md), built with Next.js.

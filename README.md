# pmon

**See what is slowing your computer down, and stop it, without leaving the
terminal.**

[![CI](https://github.com/AfonsoMartins26/pmon/actions/workflows/ci.yml/badge.svg)](https://github.com/AfonsoMartins26/pmon/actions/workflows/ci.yml)
![Go 1.24+](https://img.shields.io/badge/Go-1.24+-4FD1C5?labelColor=15181D)
![macOS and Linux](https://img.shields.io/badge/runs_on-macOS_%7C_Linux-4FD1C5?labelColor=15181D)

<p align="center">
  <img src="docs/demo.svg" width="742" alt="pmon finding a runaway process, killing it, watching CPU drop, and renicing another process">
</p>

## What it is

Your computer is always running hundreds of processes: the apps you opened, and
many more in the background. When one of them gets stuck or takes too much CPU,
everything else slows down.

pmon lists every process in your terminal, busiest first, and updates the list
every second. When you find the one causing trouble, you can:

- **stop it**, by asking it to quit or by forcing it to; or
- **slow it down**, by lowering its priority so everything else goes first.

## Why it exists

Seeing the problem and fixing it are usually separate steps. You run one command
to find the process, copy its number, and paste that into another command. Copy
the wrong number and you stop the wrong program.

pmon puts it all in one place. This is the same job done both ways:

| To deal with a runaway process | With separate commands | With pmon |
|---|---|---|
| Find it | `ps aux \| sort -nrk 3 \| head` | It is at the top of the list |
| Check it is the right one | Compare the numbers yourself | <kbd>k</kbd> opens a dialog that names it |
| Stop it | Copy its number, then `kill 4821` | <kbd>Enter</kbd> |
| See whether it worked | Run `ps` again | It leaves the list and CPU drops |
| Or just slow it down | `renice 10 -p 4821` | <kbd>r</kbd> <kbd>1</kbd> <kbd>0</kbd> <kbd>Enter</kbd> |

Larger tools such as `htop` can stop and renice processes too. pmon does less on
purpose: one table, a few keys, and a confirmation that names the process every
time.

It is also a small, readable example of systems programming in Go: reading
processes on macOS and Linux, sending signals through system calls, and drawing
an interface in the terminal.

## Try it

This runs pmon on a simulated machine, so you can kill things freely. No real
process is read or touched:

```sh
go run github.com/AfonsoMartins26/pmon/cmd/pmon@latest --demo
```

## What it does

<table>
  <tr>
    <td width="50%"><img src="docs/kill.svg" alt="The kill dialog, showing the signal, PID, user and command"></td>
    <td width="50%"><img src="docs/renice.svg" alt="The renice dialog, showing the current nice value and the new one"></td>
  </tr>
  <tr>
    <td valign="top"><b>Kill.</b> <kbd>k</kbd> asks the process to quit (SIGTERM) and <kbd>K</kbd> forces it to (SIGKILL). You see the exact target first.</td>
    <td valign="top"><b>Renice.</b> <kbd>r</kbd> changes the priority, so a heavy job yields the CPU to everything else.</td>
  </tr>
</table>

- **Live table** with the PID, user, CPU, memory and command of every process.
- **Load colors** for processes using at least 40% or 80% of a core.
- **Sort** by any column, in either direction.
- **Search** by name, command or user, filtering as you type.
- **System CPU and memory** in the header, with sparklines of recent history.

## Install

Requires Go 1.24.2 or newer.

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

Watching needs no special privileges, even for system processes. Acting on another user's
process, or raising a priority (a lower nice value), usually needs `sudo`; pmon
tells you when the system refuses.

## Keys

| Key | Action |
|---|---|
| <kbd>↑</kbd> <kbd>↓</kbd> <kbd>j</kbd> | Move the selection |
| <kbd>PgUp</kbd> <kbd>PgDn</kbd> <kbd>Home</kbd> <kbd>End</kbd> | Move by a page, or to either end |
| <kbd>c</kbd> <kbd>m</kbd> <kbd>p</kbd> <kbd>n</kbd> <kbd>u</kbd> | Sort by CPU, memory, PID, name or user; press again to reverse |
| <kbd>/</kbd> | Search; <kbd>Enter</kbd> keeps the filter, <kbd>Esc</kbd> clears it |
| <kbd>k</kbd> | Ask the process to quit (SIGTERM) |
| <kbd>K</kbd> | Force it to quit (SIGKILL) |
| <kbd>r</kbd> | Renice, from -20 (highest priority) to 19 (lowest) |
| <kbd>q</kbd> <kbd>Ctrl</kbd>+<kbd>C</kbd> | Quit |

<kbd>k</kbd> means kill, not up as in Vim. Use <kbd>↑</kbd> to move up the list.

## How it works

```mermaid
flowchart LR
    os[(Operating system)]
    proc["<b>proc</b><br>collects a snapshot"]
    view["<b>view</b><br>sorts and filters"]
    ui["<b>ui</b><br>draws the table"]
    you([You])
    actions["<b>actions</b><br>signals and renices"]

    os -->|every second| proc --> view --> ui
    ui <-->|keys| you
    ui -->|after you confirm| actions --> os
```

Three rules make it safe to act on a list that keeps moving:

- **You act on the process you picked.** The list can reorder every second, so
  the cursor follows the process, not the row. Once a dialog is open its target
  cannot change.
- **Nothing happens without a confirmation.** The dialog shows the process, its
  owner and its command first.
- **CPU means right now.** The number covers the last second, not the average
  since the process started. 100% is one full core, so a process that uses
  several can go higher.

## Development

```sh
go test ./...           # never signals or renices a real process
go run ./tools/screens  # redraws the terminal images in docs/
```

The terminal images are drawn by the real interface running on the simulated
machine in `internal/demo`. `demo.tape` is a script for recording a
GIF of the same demo with [vhs](https://github.com/charmbracelet/vhs).

The project site is in [`web/`](web/README.md), built with Next.js.

## License

[MIT](LICENSE)

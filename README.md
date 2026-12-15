# _top

`_top` is a small Go reimplementation of the process table in Linux `top`. Its purpose is to learn how Linux exposes process information to user space and how a program turns that information into CPU and memory measurements.

## Learning goals

| Area | Depth | What you should be able to explain |
| --- | --- | --- |
| Processes and `/proc` | L2 · Internal mechanisms | How a PID identifies a process and how its name and state become visible to a Go program. |
| Per-process CPU usage | L3 · Design and implementation | How two cumulative CPU-time readings and their elapsed time produce a percentage, and what `100%` represents. |
| Per-process memory usage | L3 · Design and implementation | How to obtain and display resident set size (RSS), what it measures, and why touching allocated memory can affect it. |

The primary depth is L3. The [learning project guide](LEARNING_PROJECT.md#learning-depth) defines each depth.

## Scope

The first milestone is a single snapshot of a specified PID showing its PID, name, state, and RSS. The final milestone is one plain-text table for multiple processes, sorted by CPU usage and showing PID, name, state, CPU usage, and RSS.

Outside the core scope are a TUI, interactive controls, continuous refresh, and feature parity with `top`. System-wide CPU and memory summaries are optional follow-ups.

## Status and how to run

The core learning path is complete. The one-shot process table and single-PID mode were verified in a Linux container.

On Linux with Go 1.21 or newer, run the command without arguments to print a table of processes in descending CPU usage order.

```sh
go run .
```

Pass a PID to inspect a single process. For a quick comparison of the status fields, use the current shell from an interactive session.

```sh
go run . "$$"
awk '/^(Name|Pid|State|VmRSS):/ { print }' "/proc/$$/status"
```

The CPU percentage comes from two reads of `/proc/<pid>/stat` about one second apart. One logical CPU running for the entire sample interval counts as 100%. The table uses one shared wait and reports rows with readable status and matching CPU samples. Single-PID mode reports an error if a sample cannot be read or if the process start time changes between samples.

The command displays `VmRSS` in MiB. Linux labels this field `kB` and uses 1024 bytes per unit. For example, `1536 kB` in `/proc` displays as `1.50 MiB`. If the field is absent, the RSS value displays as `unavailable`.

See the [roadmap](ROADMAP.md) for the experiments, expected observations, and milestone status.

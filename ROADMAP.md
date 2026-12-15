# _top Learning Roadmap

## Goal and depth

Build a small Go command that makes Linux process observations and resource measurements explainable. By the end of the core path, the learner should be able to trace a displayed process row from its `/proc` inputs through the CPU calculation and memory unit conversion to the output.

The primary depth is **L3 (Design and Implementation)**. The first theme introduces Linux processes and `/proc` at **L2 (Internal Mechanisms)**. A theme is complete when its result is reproducible and the learner has demonstrated the intended understanding, as described in [LEARNING_PROJECT.md](LEARNING_PROJECT.md).

## Milestones

| Milestone | Observable result | Status |
| --- | --- | --- |
| First snapshot | On Linux, the command prints PID, name, state, and RSS for a specified live process. The learner can match the output to its `/proc` entry. | Complete |
| Core command | On Linux, the command samples multiple processes and prints one table sorted by CPU usage, with PID, name, state, CPU usage, and RSS. | Complete |

## Core learning themes

### 1. Observe one process

- **Question** How does a Go program obtain the information Linux exposes about an individual process?
- **Depth** L2.
- **Experiment** Open `/proc/<pid>/status` for a live process and identify its PID, name, state, and RSS. Build a one-shot Go command that reads and displays the same fields for a specified PID. Use the RSS field directly as a starting point for the later memory experiment.
- **Observable result** The learner can trace a row back to the source fields and explain how the PID selects the process entry. Use a long-lived process for the comparison so that both reads can observe it.

### 2. Compute per-process CPU usage

- **Question** How do cumulative CPU-time counters become a CPU usage percentage for a sampling interval?
- **Depth** L3.
- **Experiment** Read the same process’s user and system CPU-time counters from `/proc/<pid>/stat` twice. Convert the counter difference to seconds and divide by the elapsed time. One logical CPU running for the full interval counts as `100%`. Compare a CPU-bound process with one that spends the interval waiting.
- **Observable result** The CPU-bound process shows higher usage over the same interval. The learner can trace one result from the raw readings to the displayed percentage and explain the chosen normalization.

### 3. Interpret per-process memory usage

- **Question** What does RSS measure, and how does the program turn the reported value into a column with a clear unit?
- **Depth** L3.
- **Experiment** Read RSS from `/proc/<pid>/status` and keep its units explicit during parsing and display. Run `go run ./examples/rss` on Linux to sample the same process before mapping a 32 MiB anonymous region, after mapping it, and after writing one byte per page.
- **Observable result** The learner can compare the two readings, explain the observed RSS change and its relationship to resident pages, and trace the displayed value to the source field and unit conversion.

### 4. Assemble the process table

- **Question** How can observations taken at different times be combined into one table while processes can appear or exit?
- **Depth** L3.
- **Experiment** Enumerate visible PIDs, take a first CPU sample for each, wait once, and read each remaining process's status and second CPU sample. Measure elapsed time per PID and sort by descending CPU usage, then ascending PID for exact ties. Skip rows without readable status or a valid pair of CPU samples. Keep rows whose status omits only RSS and display `unavailable` in that column.
- **Observable result** A controlled CPU-bound process ranks above a waiting process in a single run. A process that exits during sampling does not prevent the other rows from being displayed. The learner can explain how readings become rows and when a row has enough data for a CPU percentage.

## Learning log

- In a Linux container, a background `sleep` process exposed `Name: sleep`, `State: S (sleeping)`, `Pid: 8`, and `VmRSS: 716 kB` in `/proc/8/status`. The `Pid` matched the shell’s `$!`. After `wait` returned, the status path was absent.
- The manual observation unit is complete. The learner explained that a process can exit between checking its `/proc` directory and reading `status`.
- The Go command matched all four fields from a live `sleep` process in a Linux container. It reported a read error after the process exited and was reaped. An exited child awaiting collection had a readable status with no `VmRSS`, and the command printed `RSS: unavailable`.
- The learner explained that two runs can display different states because each reads the process state at a different point in time. The first snapshot milestone is complete.
- In a Linux container, two reads of `/proc/<pid>/stat` about 1.58 seconds apart showed the busy shell's `utime` increase from 21 to 179 ticks while its `stime` stayed at 0. The sleeping process stayed at 2 user ticks and 0 system ticks. With `getconf CLK_TCK` reporting 100, the interval uses were about 100% and 0% when one logical CPU running for the full interval counts as 100%.
- The CPU counter observation unit is complete. The learner explained why 1.25 seconds of CPU time across two threads in a one-second interval yields 125% on the chosen scale.
- The Go command now takes two CPU samples and uses the actual elapsed time. In a Linux container, it reported 99.9% for a busy process named `busy ) loop` and 0.0% for `sleep`. The busy process name exercised parsing past spaces and a closing parenthesis in `comm`. When a target exited and was reaped between samples, the command returned a read error.
- The Go CPU measurement unit is complete. The learner explained that dividing one second of CPU time by a requested one-second wait would report 100%, while dividing it by the actual 1.25-second sample interval gives 80%.
- In the Linux RSS example, mapping 32 MiB added 32768 kB to `VmSize` and left `VmRSS` at 5780 kB. Writing one byte per page left `VmSize` unchanged and raised `VmRSS` to 38632 kB. `RssAnon` rose by the same 32852 kB as `VmRSS`. These counters describe the entire process, so the increase can differ slightly from the size of the region.
- The RSS observation unit is complete. In a follow-up run that wrote to the first half of the mapping, `VmSize` was 32768 kB above its initial value and `VmRSS` rose by 16400 kB. The learner explained that the second half was already mapped and could be written without a second `mmap`.
- The Go command stores `VmRSS` as KiB and converts it to MiB for display. In a Linux container, `VmRSS: 840 kB` for a live `sleep` process displayed as `RSS: 0.82 MiB`. Sample status inputs confirmed that zero displays as `0.00 MiB`, an absent field displays as `unavailable`, and an invalid value or unit produces an error.
- The RSS display unit and memory usage theme are complete. The learner explained that dividing 1536 KiB by 1024 as integers truncates the result to 1 MiB before conversion, so the program converts to floating point before dividing.
- Two enumerations of numeric directories in a Linux container's `/proc` found a busy shell (PID 7) at 5 and 106 CPU ticks and a waiting process (PID 8) at 0 ticks in both samples. Each kept the same start time. A reaped child (PID 9) appeared only in the first sample, and a newly started child (PID 15) appeared only in the second. Only a pair of samples from the same process supports an interval CPU percentage.
- The process enumeration unit is complete. The learner explained that the newly started process had no interval CPU measurement because it had no first sample, even though its second counter read zero.
- In a Linux container, the Go table placed the busy process (100.4%) above `sleep` (0.0%). It omitted a child that disappeared during the wait and one that started during the wait, while retaining an unreaped child with `RSS` shown as `unavailable`. The no-argument table and single-PID mode were both exercised.
- The process table unit and core milestone are complete. The learner explained that running the single-PID command 100 times in sequence would put about 100 seconds between the first and last measurements. Sampling in two passes with one shared wait lets the rows describe roughly the same period.

## Optional follow-ups

- Read `/proc/stat` and `/proc/meminfo` to compare system-wide CPU and memory summaries with the per-process measurements.

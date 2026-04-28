# syshealth

A command-line system health reporter written in Go. Collects real-time CPU, memory, disk, and process metrics from the host machine and outputs a formatted report to the terminal. Supports one-shot pretty print, live watch mode, raw JSON output, and threshold-based alerting.

---

## Features

- Per-core CPU usage with ASCII progress bars
- Memory breakdown (used / available / total) with usage bar
- Disk usage per mount point
- Top 5 processes ranked by CPU and by memory
- Color-coded output: green < 60%, yellow 60–80%, red > 80%
- Live watch mode with configurable refresh interval
- Raw JSON output for piping or scripting
- Threshold alerting via `config.yaml` — exits 1 on breach

---

## Tech Stack

| Concern              | Library                                                                     |
|----------------------|-----------------------------------------------------------------------------|
| CLI framework        | [github.com/spf13/cobra](https://github.com/spf13/cobra) v1.10.2            |
| System metrics       | [github.com/shirou/gopsutil/v3](https://github.com/shirou/gopsutil) v3.24.5 |
| Terminal colors      | [github.com/fatih/color](https://github.com/fatih/color) v1.19.0            |
| Config parsing       | [gopkg.in/yaml.v3](https://pkg.go.dev/gopkg.in/yaml.v3) v3.0.1              |
| JSON output          | `encoding/json` (stdlib)                                                    |

Requires Go 1.21+.

---

## Project Structure

```
syshealth/
├── main.go                  # CLI entrypoint, cobra command, flag wiring
├── collector/
│   ├── collector.go         # SystemData struct definitions + GetAll()
│   ├── cpu.go               # Per-core CPU percent via gopsutil
│   ├── mem.go               # Virtual memory stats via gopsutil
│   ├── disk.go              # Disk partitions + usage via gopsutil
│   └── process.go           # Top-5 processes by CPU and by memory
├── reporter/
│   ├── pretty.go            # PrettyReporter: color-coded terminal output
│   └── json.go              # JSONReporter: indented JSON to stdout
├── alert/
│   └── alert.go             # Threshold checks against config.yaml
├── config.yaml              # Alert thresholds
└── go.mod
```

---

## Installation

```bash
git clone <repo>
cd syshealth
go mod tidy
go build -o syshealth .
```

---

## Usage

```bash
# One-shot pretty report (default)
./syshealth

# Refresh every 3 seconds (live watch)
./syshealth --watch 3

# Raw JSON output, printed once
./syshealth --json

# Run once, check alert thresholds — exits 0 or 1
./syshealth --alert

# Live watch + alert check on every refresh
./syshealth --watch 5 --alert

# JSON output + alert check
./syshealth --json --alert
```

### Flags

| Flag      | Type    | Default | Description                                               |
|-----------|---------|---------|-----------------------------------------------------------|
| `--watch` | `int`   | `0`     | Refresh interval in seconds. `0` = run once.              |
| `--json`  | `bool`  | `false` | Output raw JSON instead of pretty print.                  |
| `--alert` | `bool`  | `false` | Check thresholds from `config.yaml` after collecting.     |

---

## Alert Configuration

Edit `config.yaml` to set thresholds (in percent):

```yaml
cpu: 80       # alert if average CPU across all cores exceeds this
memory: 90    # alert if memory UsedPercent exceeds this
disk: 85      # alert if any mount point UsedPercent exceeds this
```

When a threshold is breached, `syshealth` prints to **stderr**:

```
ALERT: CPU usage 83.4% exceeds threshold 80.0%
ALERT: Disk /Volumes/Data usage 89.0% exceeds threshold 85.0%
```

And exits with code `1`. Exit code `0` means all metrics are within thresholds.

If `--alert` is passed and `config.yaml` is missing, the tool prints an error to stderr and exits `1`.

---

## Error Handling

- Collector errors → warning on stderr, zero-value data for that section, execution continues
- Missing `config.yaml` with `--alert` → error on stderr, exits 1
- All errors go to **stderr**; stdout is reserved for report output (important for `--json` piping)

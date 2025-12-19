# linux-sysmon

Small Linux/WSL2 system monitoring CLI written in Go.

## Features
- Memory usage from `/proc/meminfo`
- CPU usage sampled from `/proc/stat`
- Human output (default) or JSON (`--json`)
- Repeat every N seconds (`--interval N`)
- Automation-ready thresholds + exit codes:
  - `--cpu-warn N`
  - `--mem-warn N`

## Build
```bash
go build -o sysmon


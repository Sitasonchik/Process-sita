# Process Miner

A desktop system and process monitor built with Go and Fyne, inspired by htop.

## Features

- Monitor CPU usage per logical processor, memory usage, and GPU usage when supported.
- Browse running processes and search by name.
- Freeze or resume a selected process, or force-kill it after confirmation.
- Resize the window to adjust the layout.

Process CPU usage is a lifetime average, not an instantaneous measurement. GPU usage currently depends on the Linux path `/sys/class/drm/card1/device/gpu_busy_percent` and may be unavailable on other devices.

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.
- A graphical desktop environment and the native dependencies required by [Fyne](https://docs.fyne.io/started/).
- Linux for the current GPU monitoring and process-control behavior.

## Run

```sh
go run .
```

## Test

```sh
go test ./...
```

## Safety

Force-killing a process can cause data loss. Process controls are subject to operating-system permissions; avoid running the monitor as root unless necessary.

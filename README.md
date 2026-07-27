# Telescope Pruner

A high-performance lightweight Go utility and systemd service designed to automatically clean up Laravel Telescope entries (`php artisan telescope:prune`) inside running Docker containers upon system boot.

## Features

- **Automated Execution**: Runs automatically 30 seconds after system boot via systemd timer.
- **Docker-Aware**: Scans all active Docker containers dynamically.
- **Smart Detection**:
  - Checks if PHP is available inside the container (`php -v`).
  - Finds `artisan` both at root directory and inside subfolders (`find -maxdepth 3`).
  - Verifies presence of `laravel/telescope` package in `vendor/`.
- **Automatic Retry with Backoff**: Retries `telescope:prune` up to 3 times (5s, 10s, 15s delays) if a container is still initializing (e.g. database connection not yet ready).
- **Silent & Clean**: Only logs actual system/runtime errors to `journald` after all retries are exhausted (skips normal non-Telescope / non-PHP containers silently).
- **Zero Runtime Dependencies**: Compiled as a small (~2MB) static Go binary with standard library only.

## Structure

- `main.go`: Primary scanner and runner logic in Go.
- `Makefile`: Commands for building, installing, and uninstalling the service.
- `telescope-pruner.service`: Systemd oneshot service definition.
- `telescope-pruner.timer`: Systemd timer configured with `OnBootSec=30sec`.

## Installation

Building and installing systemd service:

```bash
make install
```

This will:
1. Compile the Go binary to `/usr/local/bin/telescope-pruner`.
2. Copy systemd service & timer to `/etc/systemd/system/`.
3. Reload systemd daemon and enable `telescope-pruner.timer`.

## Manual Usage & Logs

To manually trigger the pruner service:

```bash
sudo systemctl start telescope-pruner.service
```

To check status and logs:

```bash
# Check timer status
systemctl status telescope-pruner.timer

# View service logs
journalctl -u telescope-pruner -n 20 --no-pager
```

## Uninstallation

To disable systemd timer and remove all installed files:

```bash
make uninstall
```

## License

[MIT](LICENSE)

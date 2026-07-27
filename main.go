package main

import (
	"bytes"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"time"
)

func main() {
	// Only log real errors (system failures), not normal business logic
	// (e.g. container has no PHP, no artisan, no telescope → just skip silently)
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelError,
	}))
	slog.SetDefault(logger)

	containers, err := listRunningContainers()
	if err != nil {
		slog.Error("failed to list docker containers", "error", err)
		os.Exit(1)
	}

	if len(containers) == 0 {
		return
	}

	for _, c := range containers {
		processContainer(c)
	}
}

// listRunningContainers returns IDs of all currently running Docker containers.
func listRunningContainers() ([]string, error) {
	cmd := exec.Command("docker", "ps", "-q")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%w: %s", err, stderr.String())
	}

	raw := strings.TrimSpace(stdout.String())
	if raw == "" {
		return nil, nil
	}

	lines := strings.Split(raw, "\n")
	result := make([]string, 0, len(lines))
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l != "" {
			result = append(result, l)
		}
	}
	return result, nil
}

// processContainer checks a single container for Laravel Telescope and prunes if found.
func processContainer(containerID string) {
	// Step 1: Check if PHP exists in this container
	if _, err := dockerExec(containerID, "php", "-v"); err != nil {
		return // No PHP → not a PHP container, skip
	}

	// Step 2: Find the directory containing the Laravel artisan file
	artisanDir := findArtisanDir(containerID)
	if artisanDir == "" {
		return // No artisan → not a Laravel project, skip
	}

	// Step 3: Check if laravel/telescope is installed in vendor
	telescopePath := artisanDir + "/vendor/laravel/telescope"
	if _, err := dockerExec(containerID, "test", "-d", telescopePath); err != nil {
		return // No telescope package → skip
	}

	// Step 4: Run telescope:prune with retry
	// Container may be running but not fully initialized (DB not ready, etc.)
	// Retry up to 3 times with backoff: 5s, 10s, 15s
	artisanPath := artisanDir + "/artisan"
	retryDelays := []time.Duration{5 * time.Second, 10 * time.Second, 15 * time.Second}

	output, err := dockerExec(containerID, "php", artisanPath, "telescope:prune")
	if err == nil {
		return // Success on first attempt
	}

	for i, delay := range retryDelays {
		time.Sleep(delay)
		output, err = dockerExec(containerID, "php", artisanPath, "telescope:prune")
		if err == nil {
			return // Success on retry
		}
		_ = i // suppress unused warning
	}

	// All retries exhausted → log error
	slog.Error("telescope:prune failed after all retries",
		"container", containerID,
		"artisan_dir", artisanDir,
		"retries", len(retryDelays),
		"error", err,
		"output", output,
	)
}

// findArtisanDir locates the directory containing the Laravel artisan file inside a container.
// It first checks the working directory, then searches subdirectories up to depth 3.
// Returns the absolute path to the directory, or empty string if not found.
func findArtisanDir(containerID string) string {
	// Try artisan at the container's working directory first
	if _, err := dockerExec(containerID, "test", "-f", "artisan"); err == nil {
		out, err := dockerExec(containerID, "pwd")
		if err != nil {
			slog.Error("failed to get working directory",
				"container", containerID,
				"error", err,
			)
			return ""
		}
		return strings.TrimSpace(out)
	}

	// Not at workdir → search subdirectories (max depth 3, stop at first match)
	out, err := dockerExec(containerID,
		"find", ".", "-maxdepth", "3", "-name", "artisan", "-type", "f", "-print", "-quit",
	)
	if err != nil || strings.TrimSpace(out) == "" {
		return "" // No artisan found anywhere → skip
	}

	// Got a relative path like "./SubProject/artisan" → extract its directory
	relPath := strings.TrimSpace(out)
	dirOut, err := dockerExec(containerID, "dirname", relPath)
	if err != nil {
		slog.Error("failed to get dirname",
			"container", containerID,
			"path", relPath,
			"error", err,
		)
		return ""
	}

	// Resolve to absolute path
	absOut, err := dockerExec(containerID, "readlink", "-f", strings.TrimSpace(dirOut))
	if err != nil {
		// readlink might not exist in minimal containers, fall back to dirname result
		return strings.TrimSpace(dirOut)
	}
	return strings.TrimSpace(absOut)
}

// dockerExec runs a command inside a Docker container and returns its combined output.
func dockerExec(containerID string, cmdArgs ...string) (string, error) {
	args := make([]string, 0, len(cmdArgs)+2)
	args = append(args, "exec", containerID)
	args = append(args, cmdArgs...)

	cmd := exec.Command("docker", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return stdout.String() + stderr.String(), err
	}
	return stdout.String(), nil
}

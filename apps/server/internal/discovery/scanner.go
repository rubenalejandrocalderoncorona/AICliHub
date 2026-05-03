package discovery

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/rubenalejandrocalderoncorona/aicilhub/internal/adapters"
	"github.com/rubenalejandrocalderoncorona/aicilhub/internal/model"
)

// knownTools is the set of AI CLI binary names we want to discover.
var knownTools = []string{"claude", "gemini", "codex", "aider"}

// ScanProcesses returns model.Session entries for every running AI CLI
// process found on the system that is NOT already tracked in managedPIDs.
func ScanProcesses(managedPIDs map[int]bool) []model.Session {
	// ps -eo pid,ppid,comm,args — works on macOS and Linux
	out, err := exec.Command("ps", "-eo", "pid,comm,args").Output()
	if err != nil {
		return nil
	}

	var sessions []model.Session
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		pid, err := strconv.Atoi(fields[0])
		if err != nil {
			continue
		}
		if managedPIDs[pid] {
			continue
		}

		comm := filepath.Base(fields[1]) // binary name without path
		if !isKnownTool(comm) {
			continue
		}

		// Best-effort CWD lookup via lsof (macOS)
		cwd := cwdOfPID(pid)
		project := filepath.Base(cwd)
		if project == "" || project == "." {
			project = fmt.Sprintf("pid-%d", pid)
		}

		adapter := adapters.Detect(comm)
		sessions = append(sessions, model.Session{
			ID:        fmt.Sprintf("%d", pid),
			Tool:      adapter.Name(),
			CWD:       cwd,
			Project:   project,
			Status:    model.StatusRunning,
			PID:       pid,
			StartedAt: time.Now(), // approximate
		})
	}
	return sessions
}

func isKnownTool(name string) bool {
	for _, t := range knownTools {
		if name == t {
			return true
		}
	}
	return false
}

// cwdOfPID returns the working directory of a process using lsof (macOS).
func cwdOfPID(pid int) string {
	out, err := exec.Command("lsof", "-a", "-p", fmt.Sprintf("%d", pid), "-d", "cwd", "-Fn").Output()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "n") {
			return strings.TrimPrefix(line, "n")
		}
	}
	return ""
}

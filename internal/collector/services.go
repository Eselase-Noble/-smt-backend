package collector

import (
	"bufio"
	"os/exec"
	"strconv"
	"strings"

	"github.com/shirou/gopsutil/v3/process"
	"github.com/vigil/backend/internal/models"
)

// CollectServices returns the current systemd service snapshot.
// Returns nil (not an error) on non-systemd systems.
func CollectServices() []models.Service {
	// Step 1: list all service units
	listOut, err := exec.Command(
		"systemctl", "list-units",
		"--type=service", "--all",
		"--no-pager", "--plain", "--no-legend",
	).Output()
	if err != nil {
		return nil
	}

	services := parseListUnits(string(listOut))
	if len(services) == 0 {
		return nil
	}

	// Step 2: batch-query MainPID for all units in a single systemctl call
	names := make([]string, len(services))
	for i, s := range services {
		names[i] = s.Name
	}
	args := append([]string{"show", "--no-pager", "--property=Id,MainPID"}, names...)
	showOut, err := exec.Command("systemctl", args...).Output()
	if err == nil {
		applyMainPIDs(services, string(showOut))
	}

	// Step 3: enrich active services with live resource usage via gopsutil
	for i := range services {
		if services[i].PID <= 0 {
			continue
		}
		p, err := process.NewProcess(services[i].PID)
		if err != nil {
			continue
		}
		cpu, _ := p.CPUPercent()
		mi, _ := p.MemoryInfo()
		services[i].CPUPercent = cpu
		if mi != nil {
			services[i].MemoryBytes = int64(mi.RSS)
		}
	}

	return services
}

// parseListUnits parses `systemctl list-units --plain --no-legend` output.
// Lines look like:
//
//	  ssh.service           loaded active running OpenBSD Secure Shell server
//	● snapd.service         masked failed failed  Snap Daemon
func parseListUnits(output string) []models.Service {
	var out []models.Service
	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := scanner.Text()
		// strip the ● dot marker for failed/masked units
		line = strings.TrimPrefix(strings.TrimSpace(line), "●")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 4 || !strings.HasSuffix(fields[0], ".service") {
			continue
		}
		desc := ""
		if len(fields) > 4 {
			desc = strings.Join(fields[4:], " ")
		}
		out = append(out, models.Service{
			Name:        fields[0],
			LoadState:   fields[1],
			ActiveState: fields[2],
			SubState:    fields[3],
			Description: desc,
		})
	}
	return out
}

// applyMainPIDs parses `systemctl show --property=Id,MainPID` output and
// writes the MainPID back into the matching service entry.
func applyMainPIDs(services []models.Service, showOutput string) {
	idx := make(map[string]int, len(services))
	for i, s := range services {
		idx[s.Name] = i
	}

	var currentName string
	scanner := bufio.NewScanner(strings.NewReader(showOutput))
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.HasPrefix(line, "Id="):
			currentName = strings.TrimPrefix(line, "Id=")
		case strings.HasPrefix(line, "MainPID=") && currentName != "":
			pidStr := strings.TrimPrefix(line, "MainPID=")
			pid, err := strconv.ParseInt(strings.TrimSpace(pidStr), 10, 32)
			if err == nil && pid > 0 {
				if i, ok := idx[currentName]; ok {
					services[i].PID = int32(pid)
				}
			}
		}
	}
}

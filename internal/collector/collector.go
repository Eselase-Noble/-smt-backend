package collector

import (
	stdnet "net"
	"runtime"
	"sort"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	psnet "github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
	"github.com/vigil/backend/internal/models"
)

type Snapshot struct {
	Metric    models.Metric
	Processes []models.Process
	Services  []models.Service
	AgentInfo models.AgentInfo
}

func Collect() (*Snapshot, error) {
	snap := &Snapshot{}

	// CPU
	cpuPcts, err := cpu.Percent(500*time.Millisecond, false)
	if err == nil && len(cpuPcts) > 0 {
		snap.Metric.CPUUsage = cpuPcts[0]
	}

	// Memory
	vm, err := mem.VirtualMemory()
	if err == nil {
		snap.Metric.MemoryUsed = int64(vm.Used)
		snap.Metric.MemoryTotal = int64(vm.Total)
	}

	// Disk (root partition)
	du, err := disk.Usage("/")
	if err == nil {
		snap.Metric.DiskUsed = int64(du.Used)
		snap.Metric.DiskTotal = int64(du.Total)
	}

	// Network (aggregate all interfaces)
	netCounters, err := psnet.IOCounters(false)
	if err == nil && len(netCounters) > 0 {
		snap.Metric.NetRxBytes = int64(netCounters[0].BytesRecv)
		snap.Metric.NetTxBytes = int64(netCounters[0].BytesSent)
	}

	// Load average
	avg, err := load.Avg()
	if err == nil {
		snap.Metric.Load1m = avg.Load1
		snap.Metric.Load5m = avg.Load5
		snap.Metric.Load15m = avg.Load15
	}

	// Uptime
	info, err := host.Info()
	if err == nil {
		snap.Metric.UptimeSeconds = int64(info.Uptime)
		snap.AgentInfo.Hostname = info.Hostname
		snap.AgentInfo.OS = info.OS
	}

	snap.AgentInfo.Arch = runtime.GOARCH
	snap.AgentInfo.IPAddress = getOutboundIP()

	// Top processes — collect all active, then sort by CPU desc, cap at 30
	procs, err := process.Processes()
	if err == nil {
		type entry struct {
			proc models.Process
			cpu  float64
		}
		var all []entry
		for _, p := range procs {
			name, _ := p.Name()
			cpuPct, _ := p.CPUPercent()
			memPct, _ := p.MemoryPercent()
			status, _ := p.Status()

			if cpuPct < 0.01 && memPct < 0.01 {
				continue
			}
			all = append(all, entry{
				proc: models.Process{
					PID:           p.Pid,
					Name:          name,
					CPUPercent:    cpuPct,
					MemoryPercent: float64(memPct),
					Status:        statusStr(status),
				},
				cpu: cpuPct,
			})
		}
		sort.Slice(all, func(i, j int) bool { return all[i].cpu > all[j].cpu })
		if len(all) > 30 {
			all = all[:30]
		}
		for _, e := range all {
			snap.Processes = append(snap.Processes, e.proc)
		}
	}

	snap.Services = CollectServices()

	return snap, nil
}

func getOutboundIP() string {
	conn, err := stdnet.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return ""
	}
	defer conn.Close()
	return conn.LocalAddr().(*stdnet.UDPAddr).IP.String()
}

func statusStr(s []string) string {
	if len(s) > 0 {
		return s[0]
	}
	return "unknown"
}

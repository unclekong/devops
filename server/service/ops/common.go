package ops

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
)

// HostMetrics 主机实时指标
type HostMetrics struct {
	CPUPercent    float64 `json:"cpuPercent"`
	MemoryPercent float64 `json:"memoryPercent"`
	MemoryUsed    uint64  `json:"memoryUsed"`
	MemoryTotal   uint64  `json:"memoryTotal"`
	DiskPercent   float64 `json:"diskPercent"`
	DiskUsed      uint64  `json:"diskUsed"`
	DiskTotal     uint64  `json:"diskTotal"`
	NetInBytes    uint64  `json:"netInBytes"`
	NetOutBytes   uint64  `json:"netOutBytes"`
	Load1         float64 `json:"load1"`
	Load5         float64 `json:"load5"`
	Load15        float64 `json:"load15"`
}

// CollectHostMetrics 采集当前主机指标
func CollectHostMetrics() HostMetrics {
	var m HostMetrics
	if percents, err := cpu.Percent(200*time.Millisecond, false); err == nil && len(percents) > 0 {
		m.CPUPercent = round2(percents[0])
	}
	if vm, err := mem.VirtualMemory(); err == nil {
		m.MemoryPercent = round2(vm.UsedPercent)
		m.MemoryUsed = vm.Used
		m.MemoryTotal = vm.Total
	}
	if usage, err := disk.Usage(diskRoot()); err == nil {
		m.DiskPercent = round2(usage.UsedPercent)
		m.DiskUsed = usage.Used
		m.DiskTotal = usage.Total
	}
	if counters, err := net.IOCounters(false); err == nil && len(counters) > 0 {
		m.NetInBytes = counters[0].BytesRecv
		m.NetOutBytes = counters[0].BytesSent
	}
	if avg, err := load.Avg(); err == nil {
		m.Load1 = round2(avg.Load1)
		m.Load5 = round2(avg.Load5)
		m.Load15 = round2(avg.Load15)
	}
	return m
}

// HostInfo 主机基础信息
func HostInfo() map[string]any {
	info := map[string]any{}
	if h, err := host.Info(); err == nil {
		info["hostname"] = h.Hostname
		info["os"] = h.OS
		info["platform"] = h.Platform
		info["platformVersion"] = h.PlatformVersion
		info["kernelArch"] = h.KernelArch
		info["uptime"] = h.Uptime
		info["bootTime"] = h.BootTime
	}
	if hostname, err := os.Hostname(); err == nil {
		info["hostname"] = hostname
	}
	if cwd, err := os.Getwd(); err == nil {
		info["workdir"] = cwd
	}
	return info
}

func diskRoot() string {
	root, err := os.Getwd()
	if err != nil {
		return "/"
	}
	volume := filepath.VolumeName(root)
	if volume == "" {
		return "/"
	}
	return volume + string(filepath.Separator)
}

func cpuCores() int {
	if n, err := cpu.Counts(true); err == nil {
		return n
	}
	return runtime.NumCPU()
}

func round2(v float64) float64 {
	return float64(int64(v*100+0.5)) / 100
}

func currentMonth() string {
	return time.Now().Format("2006-01")
}

func recentMonths(n int) []string {
	months := make([]string, 0, n)
	now := time.Now()
	for i := n - 1; i >= 0; i-- {
		months = append(months, now.AddDate(0, -i, 0).Format("2006-01"))
	}
	return months
}

func formatBytes(v uint64) string {
	const unit = 1024
	if v < unit {
		return fmt.Sprintf("%d B", v)
	}
	div, exp := uint64(unit), 0
	for n := v / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(v)/float64(div), "KMGTPE"[exp])
}

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/gin-gonic/gin"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	psnet "github.com/shirou/gopsutil/v3/net"
)

var lastSnapshot *ioSnapshot
var lastIfaceSnapshots = make(map[string]*ifaceSnapshot)
var lastContainerNetSnapshots = make(map[string]*containerNetSnapshot)

// --- Cached latest metrics for SSE (updated by startMetricsCollector every 1s) ---
var cachedSSEEvent []byte
var cachedSSEMu sync.RWMutex
var cachedSSETimestamp time.Time // track when cache was last updated

// Cached temperature (refreshed every 5s since it's slow on macOS)
var cachedTemperature float64 = -1
var cachedTempMu sync.RWMutex
var lastTempFetch time.Time

// GET /api/system/info - System information
func handleSystemInfo(c *gin.Context) {
	// Host info
	hostInfo, err := host.Info()
	hostname := ""
	osType := ""
	platform := ""
	platformVersion := ""
	kernelVersion := ""
	var uptime uint64
	if err == nil && hostInfo != nil {
		hostname = hostInfo.Hostname
		osType = hostInfo.OS
		platform = hostInfo.Platform
		platformVersion = hostInfo.PlatformVersion
		kernelVersion = hostInfo.KernelVersion
		uptime = hostInfo.Uptime
	}

	// CPU info
	cpuModel := ""
	var cpuCores, cpuThreads int
	cpuInfos, err := cpu.Info()
	if err == nil && len(cpuInfos) > 0 {
		cpuModel = cpuInfos[0].ModelName
	}
	physicalCores, err := cpu.Counts(false)
	if err == nil {
		cpuCores = physicalCores
	}
	logicalCores, err := cpu.Counts(true)
	if err == nil {
		cpuThreads = logicalCores
	}

	// Total memory
	v, err := mem.VirtualMemory()
	var totalMemory uint64
	if err == nil && v != nil {
		totalMemory = v.Total
	}

	// Docker version
	dockerVersion := ""
	if dockerClient != nil {
		version, err := dockerClient.ServerVersion(context.Background())
		if err == nil {
			dockerVersion = version.Version
		}
	}

	c.JSON(200, gin.H{
		"hostname":        hostname,
		"os":              osType,
		"platform":        platform,
		"platformVersion": platformVersion,
		"kernelVersion":   kernelVersion,
		"cpuModel":        cpuModel,
		"cpuCores":        cpuCores,
		"cpuThreads":      cpuThreads,
		"totalMemory":     totalMemory,
		"uptime":          uptime,
		"dockerVersion":   dockerVersion,
	})
}

// GET /api/stats - System overview statistics
func handleStats(c *gin.Context) {
	if dockerClient == nil {
		c.JSON(503, gin.H{"error": "Docker client not available"})
		return
	}

	ctx := context.Background()

	// Get container list
	containers, err := dockerClient.ContainerList(ctx, types.ContainerListOptions{All: true})
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Failed to list containers: %v", err)})
		return
	}

	// Count running/stopped
	var running, stopped int
	for _, ctr := range containers {
		if ctr.State == "running" {
			running++
		} else {
			stopped++
		}
	}

	// Get images count
	images, err := dockerClient.ImageList(ctx, types.ImageListOptions{})
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Failed to list images: %v", err)})
		return
	}

	// Get system CPU and memory
	cpuPercent := getSystemCPU()
	memUsed, memTotal, memPercent := getSystemMemory()

	// Get load average
	loadAvg1, loadAvg5, loadAvg15 := getLoadAvg()

	// Get disk and network rates
	_, _, netRxRate, netTxRate := computeRates()

	// Get overall disk usage
	diskUsedPercent := getOverallDiskUsedPercent()

	// Get temperature
	temperature := getTemperature()

	// Get swap memory
	swapPercent, swapUsed, swapTotal := getSwapMemory()

	stats := gin.H{
		"totalContainers": len(containers),
		"running":         running,
		"stopped":         stopped,
		"images":          len(images),
		"cpuPercent":      cpuPercent,
		"memPercent":      memPercent,
		"memUsed":         memUsed,
		"memTotal":        memTotal,
		"loadAvg1":        loadAvg1,
		"loadAvg5":        loadAvg5,
		"loadAvg15":       loadAvg15,
		"diskUsedPercent": diskUsedPercent,
		"networkRxRate":   netRxRate,
		"networkTxRate":   netTxRate,
		"temperature":     temperature,
		"swapPercent":     swapPercent,
		"swapUsed":        swapUsed,
		"swapTotal":       swapTotal,
		"timestamp":       time.Now().Format(time.RFC3339),
	}
	c.JSON(200, stats)
}

// GET /api/stats/stream - SSE real-time system metrics stream
// Uses cached metrics from startMetricsCollector (updated every 1s) to guarantee 1s push interval.
func handleStatsStream(c *gin.Context) {
	if dockerClient == nil {
		c.JSON(503, gin.H{"error": "Docker client not available"})
		return
	}

	// Set SSE headers
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no") // prevent proxy buffering

	// CRITICAL: Flush headers immediately so browser confirms SSE connection
	c.Writer.WriteHeaderNow()
	c.Writer.Flush()

	ctx := c.Request.Context()
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	fmt.Printf("[SSE] Client connected (goroutines: %d)\n", runtime.NumGoroutine())
	defer fmt.Printf("[SSE] Client disconnected (goroutines: %d)\n", runtime.NumGoroutine())

	var lastPushedAt time.Time

	for {
		select {
		case <-ctx.Done():
			// Client disconnected — exit immediately
			return
		case <-ticker.C:
			cachedSSEMu.RLock()
			data := cachedSSEEvent
			ts := cachedSSETimestamp
			cachedSSEMu.RUnlock()

			if len(data) == 0 || !ts.After(lastPushedAt) {
				continue // no new data yet, wait for next tick
			}

			_, err := fmt.Fprintf(c.Writer, "data: %s\n\n", data)
			if err != nil {
				// Write failed — client disconnected
				return
			}
			c.Writer.Flush()
			lastPushedAt = ts
		}
	}
}

// GET /api/system/disks - Disk partition details
func handleSystemDisks(c *gin.Context) {
	disks := getDiskPartitions()
	c.JSON(200, gin.H{"disks": disks})
}

// GET /api/system/network - Network interface details with rates
func handleSystemNetwork(c *gin.Context) {
	_, _, ifaces := getRawNetIO()
	now := time.Now()

	interfaces := make([]gin.H, 0, len(ifaces))
	for _, iface := range ifaces {
		var rxRate, txRate float64
		if prev, ok := lastIfaceSnapshots[iface.Name]; ok {
			elapsed := now.Sub(prev.timestamp).Seconds()
			if elapsed > 0 {
				rxRate = float64(iface.BytesRecv-prev.rxBytes) / elapsed
				txRate = float64(iface.BytesSent-prev.txBytes) / elapsed
				if rxRate < 0 {
					rxRate = 0
				}
				if txRate < 0 {
					txRate = 0
				}
			}
		}
		lastIfaceSnapshots[iface.Name] = &ifaceSnapshot{
			rxBytes:   iface.BytesRecv,
			txBytes:   iface.BytesSent,
			timestamp: now,
		}
		interfaces = append(interfaces, gin.H{
			"name":    iface.Name,
			"rxBytes": iface.BytesRecv,
			"txBytes": iface.BytesSent,
			"rxRate":  rxRate,
			"txRate":  txRate,
		})
	}
	c.JSON(200, gin.H{"interfaces": interfaces})
}

// --- Metrics Collection Helper Functions ---

// startMetricsCollector starts a background goroutine that collects and persists metrics
// and updates the cached SSE event every second for real-time streaming.
func startMetricsCollector() {
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if dockerClient == nil {
				continue
			}

			ctx := context.Background()

			// Collect system metrics
			cpuPercent := getSystemCPU()
			memUsed, memTotal, memPercent := getSystemMemory()
			loadAvg1, loadAvg5, loadAvg15 := getLoadAvg()
			diskReadRate, diskWriteRate, netRxRate, netTxRate := computeRates()
			temperature := getCachedTemperature()
			swapPercent, swapUsed, swapTotalVal := getSwapMemory()
			diskUsedPercent := getOverallDiskUsedPercent()

			// Persist to DB (only if db is available)
			if db != nil {
				writeSystemMetrics(cpuPercent, memPercent, memUsed, memTotal, diskReadRate, diskWriteRate, netRxRate, netTxRate, loadAvg1, loadAvg5, loadAvg15, temperature, swapPercent)
			}

			// Collect container metrics (parallel)
			containers, err := dockerClient.ContainerList(ctx, types.ContainerListOptions{All: false})
			if err != nil {
				// Still update SSE with system-only data
				buildAndCacheSSEEvent(cpuPercent, memPercent, memUsed, memTotal, loadAvg1, loadAvg5, loadAvg15,
					diskReadRate, diskWriteRate, diskUsedPercent, netRxRate, netTxRate, temperature,
					swapPercent, swapUsed, swapTotalVal, nil, 0)
				continue
			}

			// Get image count for SSE
			imageList, _ := dockerClient.ImageList(ctx, types.ImageListOptions{})
			imageCount := len(imageList)

			type containerStat struct {
				id        string
				name      string
				cpu       float64
				memory    uint64
				memLimit  uint64
				networkRx float64
				networkTx float64
			}

			var wg sync.WaitGroup
			statsCh := make(chan containerStat, len(containers))

			for _, ctr := range containers {
				wg.Add(1)
				go func(c types.Container) {
					defer wg.Done()
					// Single Docker API call per container for both CPU/mem and network
					cpuPct, memUsage, memLimit, rxRate, txRate := getContainerAllStats(ctx, c.ID)
					name := ""
					if len(c.Names) > 0 {
						name = strings.TrimPrefix(c.Names[0], "/")
					}
					statsCh <- containerStat{
						id: c.ID[:12], name: name,
						cpu: cpuPct, memory: memUsage, memLimit: memLimit,
						networkRx: rxRate, networkTx: txRate,
					}
				}(ctr)
			}
			wg.Wait()
			close(statsCh)

			containerStats := make([]gin.H, 0, len(containers))
			for s := range statsCh {
				containerStats = append(containerStats, gin.H{
					"id":          s.id,
					"name":        s.name,
					"cpu":         roundFloat(s.cpu, 2),
					"memory":      s.memory,
					"memoryLimit": s.memLimit,
					"networkRx":   roundFloat(s.networkRx, 2),
					"networkTx":   roundFloat(s.networkTx, 2),
				})
			}

			// Persist container metrics to DB (synchronous to avoid SQLite BUSY conflicts)
			if db != nil {
				for _, ctr := range containers {
					cpuPct, memUsage, memLimit := getContainerResourceSnapshot(ctx, ctr.ID)
					name := ""
					if len(ctr.Names) > 0 {
						name = strings.TrimPrefix(ctr.Names[0], "/")
					}

					var netRxC, netTxC uint64
					statsResp, err := dockerClient.ContainerStats(ctx, ctr.ID, false)
					if err == nil {
						var statsJSON types.StatsJSON
						if json.NewDecoder(statsResp.Body).Decode(&statsJSON) == nil {
							for _, ns := range statsJSON.Networks {
								netRxC += ns.RxBytes
								netTxC += ns.TxBytes
							}
						}
						statsResp.Body.Close()
					}

					writeContainerMetrics(ctr.ID[:12], name, roundFloat(cpuPct, 2), memUsage, memLimit, netRxC, netTxC)
				}
			}

			// Build and cache the SSE event
			buildAndCacheSSEEvent(cpuPercent, memPercent, memUsed, memTotal, loadAvg1, loadAvg5, loadAvg15,
				diskReadRate, diskWriteRate, diskUsedPercent, netRxRate, netTxRate, temperature,
				swapPercent, swapUsed, swapTotalVal, containerStats, imageCount)
		}
	}()
}

// buildAndCacheSSEEvent constructs the SSE JSON payload and stores it for streaming
func buildAndCacheSSEEvent(cpuPercent, memPercent float64, memUsed, memTotal uint64,
	loadAvg1, loadAvg5, loadAvg15, diskReadRate, diskWriteRate, diskUsedPercent,
	netRxRate, netTxRate, temperature, swapPercent float64, swapUsed, swapTotal uint64,
	containerStats []gin.H, imageCount int) {

	event := gin.H{
		"containers": containerStats,
		"imageCount": imageCount,
		"system": gin.H{
			"cpuPercent":      cpuPercent,
			"memPercent":      memPercent,
			"memUsed":         memUsed,
			"memTotal":        memTotal,
			"loadAvg1":        loadAvg1,
			"loadAvg5":        loadAvg5,
			"loadAvg15":       loadAvg15,
			"diskReadRate":    diskReadRate,
			"diskWriteRate":   diskWriteRate,
			"diskUsedPercent": diskUsedPercent,
			"networkRxRate":   netRxRate,
			"networkTxRate":   netTxRate,
			"temperature":     temperature,
			"swapPercent":     swapPercent,
			"swapUsed":        swapUsed,
			"swapTotal":       swapTotal,
		},
		"timestamp": time.Now().Format(time.RFC3339),
	}
	data, _ := json.Marshal(event)

	cachedSSEMu.Lock()
	cachedSSEEvent = data
	cachedSSETimestamp = time.Now()
	cachedSSEMu.Unlock()
}

// --- System Metrics Helper Functions ---

// getSystemCPU returns overall system CPU usage percentage
func getSystemCPU() float64 {
	percents, err := cpu.Percent(100*time.Millisecond, false)
	if err != nil || len(percents) == 0 {
		return 0.0
	}
	return roundFloat(percents[0], 1)
}

// getSystemMemory returns used bytes, total bytes, and percentage
func getSystemMemory() (used, total uint64, percent float64) {
	v, err := mem.VirtualMemory()
	if err != nil {
		return 0, 0, 0
	}
	return v.Used, v.Total, roundFloat(v.UsedPercent, 1)
}

// roundFloat rounds a float64 to the given number of decimal places
func roundFloat(val float64, precision int) float64 {
	format := "%." + strconv.Itoa(precision) + "f"
	result, _ := strconv.ParseFloat(fmt.Sprintf(format, val), 64)
	return result
}

// getLoadAvg returns 1/5/15 minute load averages
func getLoadAvg() (load1, load5, load15 float64) {
	avg, err := load.Avg()
	if err != nil || avg == nil {
		return 0, 0, 0
	}
	return roundFloat(avg.Load1, 2), roundFloat(avg.Load5, 2), roundFloat(avg.Load15, 2)
}

// virtualFSTypes contains filesystem types to exclude from disk listing
var virtualFSTypes = map[string]bool{
	"devfs": true, "devtmpfs": true, "tmpfs": true, "sysfs": true,
	"proc": true, "procfs": true, "cgroup": true, "cgroup2": true,
	"debugfs": true, "securityfs": true, "nsfs": true,
	"autofs": true, "squashfs": true,
	// macOS specific pseudo-fs
	"synthfs": true,
}

// virtualMountPrefixes are mount point prefixes to exclude
var virtualMountPrefixes = []string{"/dev", "/sys", "/proc"}

// isVirtualFS returns true if the partition should be excluded
func isVirtualFS(p disk.PartitionStat) bool {
	if virtualFSTypes[p.Fstype] {
		return true
	}
	for _, prefix := range virtualMountPrefixes {
		if strings.HasPrefix(p.Mountpoint, prefix) {
			return true
		}
	}
	// 过滤 macOS 系统卷（APFS 快照卷和系统内部分区）
	if strings.HasPrefix(p.Mountpoint, "/System/Volumes/") {
		return true
	}
	// 过滤 autofs 伪设备（如 map auto_home, map -fstab）
	if strings.HasPrefix(p.Device, "map ") {
		return true
	}
	return false
}

// getDiskPartitions returns filtered disk partition usage info
func getDiskPartitions() []gin.H {
	// Use Partitions(true) to include ALL mounted filesystems (external drives,
	// network mounts, OrbStack volumes, etc.), then filter out virtual ones.
	partitions, err := disk.Partitions(true)
	if err != nil {
		return nil
	}
	seen := make(map[string]bool) // deduplicate by mountpoint
	result := make([]gin.H, 0)
	for _, p := range partitions {
		if isVirtualFS(p) {
			continue
		}
		if seen[p.Mountpoint] {
			continue
		}
		usage, err := disk.Usage(p.Mountpoint)
		if err != nil || usage == nil || usage.Total == 0 {
			continue
		}
		seen[p.Mountpoint] = true
		result = append(result, gin.H{
			"mountpoint":  p.Mountpoint,
			"device":      p.Device,
			"fstype":      p.Fstype,
			"total":       usage.Total,
			"used":        usage.Used,
			"free":        usage.Free,
			"usedPercent": roundFloat(usage.UsedPercent, 1),
		})
	}
	return result
}

// getOverallDiskUsedPercent returns the usage percent of the root or primary partition
func getOverallDiskUsedPercent() float64 {
	usage, err := disk.Usage("/")
	if err != nil || usage == nil {
		return 0
	}
	return roundFloat(usage.UsedPercent, 1)
}

// getRawDiskIO returns total disk read and write bytes across all devices
func getRawDiskIO() (readBytes, writeBytes uint64) {
	counters, err := disk.IOCounters()
	if err != nil {
		return 0, 0
	}
	for _, c := range counters {
		readBytes += c.ReadBytes
		writeBytes += c.WriteBytes
	}
	return
}

// getRawNetIO returns total rx/tx bytes and per-interface data (excluding loopback)
func getRawNetIO() (totalRx, totalTx uint64, ifaces []psnet.IOCountersStat) {
	counters, err := psnet.IOCounters(true)
	if err != nil {
		return 0, 0, nil
	}
	filtered := make([]psnet.IOCountersStat, 0)
	for _, c := range counters {
		if c.Name == "lo" || c.Name == "lo0" {
			continue
		}
		filtered = append(filtered, c)
		totalRx += c.BytesRecv
		totalTx += c.BytesSent
	}
	return totalRx, totalTx, filtered
}

// getTemperature returns the highest sensor temperature, or -1 if unavailable.
// On macOS Apple Silicon, gopsutil cannot read temperatures, so we fall back to
// scanning all IOKit temperature properties via ioreg (no sudo required).
func getTemperature() float64 {
	// Try gopsutil first (works on Linux, Intel Mac with SMC)
	temps, err := host.SensorsTemperatures()
	if err == nil && len(temps) > 0 {
		var maxTemp float64
		for _, t := range temps {
			if t.Temperature > 0 && t.Temperature < 120 && t.Temperature > maxTemp {
				maxTemp = t.Temperature
			}
		}
		if maxTemp > 0 {
			return roundFloat(maxTemp, 1)
		}
	}

	// macOS fallback: scan ALL temperature readings from IOKit registry.
	// This covers battery, SOC die, PMU, GPU, and other thermal sensors.
	if runtime.GOOS == "darwin" {
		temp := getMacOSMaxTemperature()
		if temp > 0 {
			return roundFloat(temp, 1)
		}
	}

	return -1
}

// getCachedTemperature returns temperature with 5-second caching to avoid
// blocking the 1s metrics collector (ioreg is slow on macOS).
func getCachedTemperature() float64 {
	cachedTempMu.RLock()
	if time.Since(lastTempFetch) < 5*time.Second {
		val := cachedTemperature
		cachedTempMu.RUnlock()
		return val
	}
	cachedTempMu.RUnlock()

	val := getTemperature()
	cachedTempMu.Lock()
	cachedTemperature = val
	lastTempFetch = time.Now()
	cachedTempMu.Unlock()
	return val
}

// getMacOSMaxTemperature scans ioreg for ALL temperature-related properties
// and returns the highest valid reading in Celsius.
// Covers: AppleSmartBattery, SOC thermal sensors, PMU, GPU, etc.
func getMacOSMaxTemperature() float64 {
	// Use shell pipe: ioreg dumps the full IOKit registry, grep filters
	// temperature entries efficiently without loading everything into Go memory.
	cmd := exec.Command("sh", "-c", `ioreg -l 2>/dev/null | grep -i '"[^"]*[Tt]emp[^"]*"\s*=\s*[0-9]'`)
	out, err := cmd.Output()
	if err != nil || len(out) == 0 {
		return -1
	}

	// Match all temperature property lines: "SomeTemperature" = 12345
	re := regexp.MustCompile(`"([^"]*[Tt]emp[^"]*)"\s*=\s*(\d+)`)
	matches := re.FindAllStringSubmatch(string(out), -1)

	var maxTemp float64 = -1
	for _, match := range matches {
		if len(match) < 3 {
			continue
		}
		name := strings.ToLower(match[1])
		raw, err := strconv.ParseFloat(match[2], 64)
		if err != nil || raw <= 0 {
			continue
		}

		// Skip non-current-reading properties (limits, thresholds, etc.)
		if strings.Contains(name, "max") || strings.Contains(name, "critical") ||
			strings.Contains(name, "limit") || strings.Contains(name, "target") {
			continue
		}

		// Convert to Celsius based on value range heuristic:
		var tempC float64
		switch {
		case raw > 1000:
			// deciKelvin (e.g., 2931 → 293.1K → 19.95°C) — used by AppleSmartBattery
			tempC = raw/10.0 - 273.15
		case raw > 150:
			// centidegrees Celsius (e.g., 4500 → 45.0°C)
			tempC = raw / 100.0
		default:
			// already Celsius
			tempC = raw
		}

		// Sanity check: reasonable range 0–120°C
		if tempC > 0 && tempC < 120 && tempC > maxTemp {
			maxTemp = tempC
		}
	}

	return maxTemp
}

// computeRates computes per-second rates by diffing current snapshot vs previous
func computeRates() (diskReadRate, diskWriteRate, netRxRate, netTxRate float64) {
	diskR, diskW := getRawDiskIO()
	netRx, netTx, _ := getRawNetIO()
	now := time.Now()

	current := &ioSnapshot{
		diskReadBytes:  diskR,
		diskWriteBytes: diskW,
		netRxBytes:     netRx,
		netTxBytes:     netTx,
		timestamp:      now,
	}

	if lastSnapshot != nil {
		elapsed := now.Sub(lastSnapshot.timestamp).Seconds()
		if elapsed > 0 {
			diskReadRate = float64(current.diskReadBytes-lastSnapshot.diskReadBytes) / elapsed
			diskWriteRate = float64(current.diskWriteBytes-lastSnapshot.diskWriteBytes) / elapsed
			netRxRate = float64(current.netRxBytes-lastSnapshot.netRxBytes) / elapsed
			netTxRate = float64(current.netTxBytes-lastSnapshot.netTxBytes) / elapsed
			// Clamp negative values (counter reset)
			if diskReadRate < 0 {
				diskReadRate = 0
			}
			if diskWriteRate < 0 {
				diskWriteRate = 0
			}
			if netRxRate < 0 {
				netRxRate = 0
			}
			if netTxRate < 0 {
				netTxRate = 0
			}
		}
	}
	lastSnapshot = current
	return
}

// getSwapMemory returns swap usage info
func getSwapMemory() (swapPercent float64, swapUsed, swapTotal uint64) {
	swap, err := mem.SwapMemory()
	if err != nil || swap == nil {
		return 0, 0, 0
	}
	if swap.Total == 0 {
		return 0, 0, 0
	}
	return roundFloat(swap.UsedPercent, 1), swap.Used, swap.Total
}

// getContainerNetworkRates fetches Docker stats for a container, computes network rx/tx rates
func getContainerNetworkRates(ctx context.Context, containerID string) (rxRate, txRate float64, rxBytes, txBytes uint64) {
	statsResp, err := dockerClient.ContainerStats(ctx, containerID, false)
	if err != nil {
		return 0, 0, 0, 0
	}
	defer statsResp.Body.Close()

	var statsJSON types.StatsJSON
	if err := json.NewDecoder(statsResp.Body).Decode(&statsJSON); err != nil {
		return 0, 0, 0, 0
	}

	for _, ns := range statsJSON.Networks {
		rxBytes += ns.RxBytes
		txBytes += ns.TxBytes
	}

	now := time.Now()
	shortID := containerID
	if len(shortID) > 12 {
		shortID = shortID[:12]
	}
	if prev, ok := lastContainerNetSnapshots[shortID]; ok {
		elapsed := now.Sub(prev.timestamp).Seconds()
		if elapsed > 0 {
			rxRate = float64(rxBytes-prev.rxBytes) / elapsed
			txRate = float64(txBytes-prev.txBytes) / elapsed
			if rxRate < 0 {
				rxRate = 0
			}
			if txRate < 0 {
				txRate = 0
			}
		}
	}
	lastContainerNetSnapshots[shortID] = &containerNetSnapshot{
		rxBytes:   rxBytes,
		txBytes:   txBytes,
		timestamp: now,
	}
	return
}

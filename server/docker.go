package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/api/types/container"
	"github.com/gin-gonic/gin"
)

// GET /api/containers - List all containers
func handleContainers(c *gin.Context) {
	if dockerClient == nil {
		c.JSON(503, gin.H{"error": "Docker client not available"})
		return
	}

	ctx := context.Background()
	containers, err := dockerClient.ContainerList(ctx, types.ContainerListOptions{All: true})
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Failed to list containers: %v", err)})
		return
	}

	result := make([]gin.H, 0, len(containers))
	for _, ctr := range containers {
		name := ""
		if len(ctr.Names) > 0 {
			name = strings.TrimPrefix(ctr.Names[0], "/")
		}

		cpuPct := 0.0
		var memUsage, memLimit uint64
		var netRx, netTx float64

		// Get stats for running containers
		if ctr.State == "running" {
			cpuPct, memUsage, memLimit, netRx, netTx = getContainerAllStats(ctx, ctr.ID)
		}

		// Health status
		health := ""
		if ctr.State == "running" {
			health = "healthy"
			// Check if container has health check configured
			if strings.Contains(ctr.Status, "(healthy)") {
				health = "healthy"
			} else if strings.Contains(ctr.Status, "(unhealthy)") {
				health = "unhealthy"
			} else if strings.Contains(ctr.Status, "(health:") {
				health = "starting"
			} else {
				// No health check configured
				health = "none"
			}
		} else {
			health = "stopped"
		}

		// Ports
		ports := make([]gin.H, 0)
		for _, p := range ctr.Ports {
			portEntry := gin.H{
				"privatePort": p.PrivatePort,
				"type":        p.Type,
			}
			if p.PublicPort > 0 {
				portEntry["publicPort"] = p.PublicPort
			}
			if p.IP != "" {
				portEntry["ip"] = p.IP
			}
			ports = append(ports, portEntry)
		}

		result = append(result, gin.H{
			"id":                ctr.ID[:12],
			"name":              name,
			"image":             ctr.Image,
			"status":            ctr.Status,
			"state":             ctr.State,
			"cpu":               roundFloat(cpuPct, 2),
			"memory":            memUsage,
			"memoryLimit":       memLimit,
			"networkRx":         netRx,
			"networkTx":         netTx,
			"health":            health,
			"ports":             ports,
			"created":           time.Unix(ctr.Created, 0).Format(time.RFC3339),
			"composeProject":    ctr.Labels["com.docker.compose.project"],
			"composeWorkingDir": ctr.Labels["com.docker.compose.project.working_dir"],
			"composeService":    ctr.Labels["com.docker.compose.service"],
		})
	}

	c.JSON(200, result)
}

// GET /api/containers/:id/stats - Single container resource snapshot
func handleContainerStats(c *gin.Context) {
	if dockerClient == nil {
		c.JSON(503, gin.H{"error": "Docker client not available"})
		return
	}

	containerID := c.Param("id")
	ctx := context.Background()

	statsResp, err := dockerClient.ContainerStats(ctx, containerID, false)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Failed to get container stats: %v", err)})
		return
	}
	defer statsResp.Body.Close()

	var statsJSON types.StatsJSON
	if err := json.NewDecoder(statsResp.Body).Decode(&statsJSON); err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Failed to decode stats: %v", err)})
		return
	}

	cpuPercent := calculateCPUPercent(&statsJSON)
	memUsage := statsJSON.MemoryStats.Usage
	memLimit := statsJSON.MemoryStats.Limit

	// Calculate network I/O
	var netRx, netTx uint64
	for _, netStats := range statsJSON.Networks {
		netRx += netStats.RxBytes
		netTx += netStats.TxBytes
	}

	c.JSON(200, gin.H{
		"cpu":         roundFloat(cpuPercent, 2),
		"memory":      memUsage,
		"memoryLimit": memLimit,
		"networkRx":   netRx,
		"networkTx":   netTx,
	})
}

// GET /api/images - List all images
func handleImages(c *gin.Context) {
	if dockerClient == nil {
		c.JSON(503, gin.H{"error": "Docker client not available"})
		return
	}

	ctx := context.Background()
	images, err := dockerClient.ImageList(ctx, types.ImageListOptions{})
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Failed to list images: %v", err)})
		return
	}

	result := make([]gin.H, 0, len(images))
	for _, img := range images {
		name := "<none>"
		tag := "<none>"
		if len(img.RepoTags) > 0 {
			parts := strings.SplitN(img.RepoTags[0], ":", 2)
			name = parts[0]
			if len(parts) > 1 {
				tag = parts[1]
			}
		}

		result = append(result, gin.H{
			"id":      img.ID[:19], // sha256:first12chars
			"name":    name,
			"tag":     tag,
			"size":    img.Size,
			"created": time.Unix(img.Created, 0).Format(time.RFC3339),
		})
	}

	c.JSON(200, result)
}

// GET /api/logs/:id - Container logs (with tail parameter)
func handleLogs(c *gin.Context) {
	if dockerClient == nil {
		c.JSON(503, gin.H{"error": "Docker client not available"})
		return
	}

	containerID := c.Param("id")
	tail := c.DefaultQuery("tail", "100")

	ctx := context.Background()
	reader, err := dockerClient.ContainerLogs(ctx, containerID, types.ContainerLogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Tail:       tail,
		Timestamps: true,
	})
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Failed to get logs: %v", err)})
		return
	}
	defer reader.Close()

	logs := make([]string, 0)
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := scanner.Text()
		// Docker log lines have 8-byte header, strip it
		if len(line) > 8 {
			line = line[8:]
		}
		if line != "" {
			logs = append(logs, line)
		}
	}

	c.JSON(200, gin.H{"logs": logs})
}

// GET /api/logs/:id/stream - SSE real-time log stream
func handleLogsStream(c *gin.Context) {
	if dockerClient == nil {
		c.JSON(503, gin.H{"error": "Docker client not available"})
		return
	}

	containerID := c.Param("id")
	ctx := c.Request.Context()

	reader, err := dockerClient.ContainerLogs(ctx, containerID, types.ContainerLogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     true,
		Tail:       "10",
		Timestamps: true,
	})
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Failed to stream logs: %v", err)})
		return
	}
	defer reader.Close()

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")

	c.Stream(func(w io.Writer) bool {
		buf := make([]byte, 4096)
		n, err := reader.Read(buf)
		if err != nil {
			return false
		}

		line := string(buf[:n])
		// Strip 8-byte Docker log header
		if len(line) > 8 {
			line = line[8:]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			return true
		}

		// Determine stream type from Docker header byte
		streamType := "stdout"
		if n > 0 && buf[0] == 2 {
			streamType = "stderr"
		}

		event := gin.H{
			"message":   line,
			"timestamp": time.Now().Format(time.RFC3339),
			"stream":    streamType,
		}
		data, _ := json.Marshal(event)
		fmt.Fprintf(w, "data: %s\n\n", data)
		c.Writer.Flush()
		return true
	})
}

// POST /api/containers/:id/start
func handleContainerStart(c *gin.Context) {
	if dockerClient == nil {
		c.JSON(503, gin.H{"error": "Docker client not available"})
		return
	}

	containerID := c.Param("id")
	ctx := context.Background()

	if err := dockerClient.ContainerStart(ctx, containerID, types.ContainerStartOptions{}); err != nil {
		c.JSON(500, gin.H{"success": false, "message": fmt.Sprintf("Failed to start container: %v", err)})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Container started successfully"})
}

// POST /api/containers/:id/stop
func handleContainerStop(c *gin.Context) {
	if dockerClient == nil {
		c.JSON(503, gin.H{"error": "Docker client not available"})
		return
	}

	containerID := c.Param("id")
	ctx := context.Background()

	if err := dockerClient.ContainerStop(ctx, containerID, container.StopOptions{}); err != nil {
		c.JSON(500, gin.H{"success": false, "message": fmt.Sprintf("Failed to stop container: %v", err)})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Container stopped successfully"})
}

// POST /api/containers/:id/restart
func handleContainerRestart(c *gin.Context) {
	if dockerClient == nil {
		c.JSON(503, gin.H{"error": "Docker client not available"})
		return
	}

	containerID := c.Param("id")
	ctx := context.Background()

	if err := dockerClient.ContainerRestart(ctx, containerID, container.StopOptions{}); err != nil {
		c.JSON(500, gin.H{"success": false, "message": fmt.Sprintf("Failed to restart container: %v", err)})
		return
	}
	c.JSON(200, gin.H{"success": true, "message": "Container restarted successfully"})
}

// --- Docker Helper Functions ---

// calculateCPUPercent calculates CPU percentage from Docker stats
func calculateCPUPercent(stats *types.StatsJSON) float64 {
	cpuDelta := float64(stats.CPUStats.CPUUsage.TotalUsage - stats.PreCPUStats.CPUUsage.TotalUsage)
	systemDelta := float64(stats.CPUStats.SystemUsage - stats.PreCPUStats.SystemUsage)

	if systemDelta <= 0.0 || cpuDelta < 0.0 {
		return 0.0
	}

	numCPUs := float64(stats.CPUStats.OnlineCPUs)
	if numCPUs == 0 {
		numCPUs = float64(len(stats.CPUStats.CPUUsage.PercpuUsage))
	}
	if numCPUs == 0 {
		numCPUs = 1.0
	}

	return (cpuDelta / systemDelta) * numCPUs * 100.0
}

// getContainerResourceSnapshot gets CPU% and memory for a container (one-shot)
func getContainerResourceSnapshot(ctx context.Context, containerID string) (cpuPercent float64, memUsage, memLimit uint64) {
	statsResp, err := dockerClient.ContainerStats(ctx, containerID, false)
	if err != nil {
		return 0, 0, 0
	}
	defer statsResp.Body.Close()

	var statsJSON types.StatsJSON
	if err := json.NewDecoder(statsResp.Body).Decode(&statsJSON); err != nil {
		return 0, 0, 0
	}

	cpuPercent = calculateCPUPercent(&statsJSON)
	memUsage = statsJSON.MemoryStats.Usage
	memLimit = statsJSON.MemoryStats.Limit
	return
}

// getContainerAllStats gets CPU%, memory, and network rates from a single Docker API call.
// This avoids the overhead of calling ContainerStats twice per container.
func getContainerAllStats(ctx context.Context, containerID string) (cpuPercent float64, memUsage, memLimit uint64, rxRate, txRate float64) {
	statsResp, err := dockerClient.ContainerStats(ctx, containerID, false)
	if err != nil {
		return 0, 0, 0, 0, 0
	}
	defer statsResp.Body.Close()

	var statsJSON types.StatsJSON
	if err := json.NewDecoder(statsResp.Body).Decode(&statsJSON); err != nil {
		return 0, 0, 0, 0, 0
	}

	cpuPercent = calculateCPUPercent(&statsJSON)
	memUsage = statsJSON.MemoryStats.Usage
	memLimit = statsJSON.MemoryStats.Limit

	// Calculate network rates
	var rxBytes, txBytes uint64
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

// --- Group Operations (Compose Project) ---

// POST /api/containers/group/:project/start - Start all containers in a compose project
func handleGroupStart(c *gin.Context) {
	if dockerClient == nil {
		c.JSON(503, gin.H{"error": "Docker client not available"})
		return
	}

	project := c.Param("project")
	ctx := context.Background()

	containers, err := dockerClient.ContainerList(ctx, types.ContainerListOptions{All: true})
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Failed to list containers: %v", err)})
		return
	}

	started := 0
	failed := 0
	var errors []string

	for _, ctr := range containers {
		if ctr.Labels["com.docker.compose.project"] != project {
			continue
		}
		if ctr.State == "running" {
			continue
		}
		if err := dockerClient.ContainerStart(ctx, ctr.ID, types.ContainerStartOptions{}); err != nil {
			failed++
			errors = append(errors, fmt.Sprintf("%s: %v", ctr.ID[:12], err))
		} else {
			started++
		}
	}

	resp := gin.H{
		"success": failed == 0,
		"message": fmt.Sprintf("Started %d containers", started),
		"started": started,
	}
	if failed > 0 {
		resp["failed"] = failed
		resp["errors"] = errors
		resp["message"] = fmt.Sprintf("Started %d containers, %d failed", started, failed)
	}
	c.JSON(200, resp)
}

// POST /api/containers/group/:project/stop - Stop all running containers in a compose project
func handleGroupStop(c *gin.Context) {
	if dockerClient == nil {
		c.JSON(503, gin.H{"error": "Docker client not available"})
		return
	}

	project := c.Param("project")
	ctx := context.Background()

	containers, err := dockerClient.ContainerList(ctx, types.ContainerListOptions{All: true})
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Failed to list containers: %v", err)})
		return
	}

	stopped := 0
	failed := 0
	var errors []string

	for _, ctr := range containers {
		if ctr.Labels["com.docker.compose.project"] != project {
			continue
		}
		if ctr.State != "running" {
			continue
		}
		if err := dockerClient.ContainerStop(ctx, ctr.ID, container.StopOptions{}); err != nil {
			failed++
			errors = append(errors, fmt.Sprintf("%s: %v", ctr.ID[:12], err))
		} else {
			stopped++
		}
	}

	resp := gin.H{
		"success": failed == 0,
		"message": fmt.Sprintf("Stopped %d containers", stopped),
		"stopped": stopped,
	}
	if failed > 0 {
		resp["failed"] = failed
		resp["errors"] = errors
		resp["message"] = fmt.Sprintf("Stopped %d containers, %d failed", stopped, failed)
	}
	c.JSON(200, resp)
}

// POST /api/containers/group/:project/restart - Restart all containers in a compose project
func handleGroupRestart(c *gin.Context) {
	if dockerClient == nil {
		c.JSON(503, gin.H{"error": "Docker client not available"})
		return
	}

	project := c.Param("project")
	ctx := context.Background()

	containers, err := dockerClient.ContainerList(ctx, types.ContainerListOptions{All: true})
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Failed to list containers: %v", err)})
		return
	}

	restarted := 0
	failed := 0
	var errors []string

	for _, ctr := range containers {
		if ctr.Labels["com.docker.compose.project"] != project {
			continue
		}
		if err := dockerClient.ContainerRestart(ctx, ctr.ID, container.StopOptions{}); err != nil {
			failed++
			errors = append(errors, fmt.Sprintf("%s: %v", ctr.ID[:12], err))
		} else {
			restarted++
		}
	}

	resp := gin.H{
		"success":   failed == 0,
		"message":   fmt.Sprintf("Restarted %d containers", restarted),
		"restarted": restarted,
	}
	if failed > 0 {
		resp["failed"] = failed
		resp["errors"] = errors
		resp["message"] = fmt.Sprintf("Restarted %d containers, %d failed", restarted, failed)
	}
	c.JSON(200, resp)
}

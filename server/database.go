package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	_ "modernc.org/sqlite"
)

// writeWithRetry retries a write operation on SQLITE_BUSY errors
func writeWithRetry(fn func() error, maxRetries int) error {
	for i := 0; i < maxRetries; i++ {
		err := fn()
		if err == nil {
			return nil
		}
		if strings.Contains(err.Error(), "SQLITE_BUSY") || strings.Contains(err.Error(), "database is locked") {
			time.Sleep(time.Duration(100*(i+1)) * time.Millisecond)
			continue
		}
		return err
	}
	return fmt.Errorf("write failed after %d retries", maxRetries)
}

var db *sql.DB

func initDB(dbPath string) (*sql.DB, error) {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create db directory: %w", err)
	}

	database, err := sql.Open("sqlite", dbPath+"?_busy_timeout=10000&_journal_mode=WAL&_synchronous=NORMAL")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// SQLite single connection to avoid SQLITE_BUSY lock conflicts
	database.SetMaxOpenConns(1)
	database.SetMaxIdleConns(1)

	// Create tables
	schema := `
	CREATE TABLE IF NOT EXISTS system_metrics (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
		cpu_percent REAL,
		mem_percent REAL,
		mem_used INTEGER,
		mem_total INTEGER,
		disk_read_rate REAL,
		disk_write_rate REAL,
		net_rx_rate REAL,
		net_tx_rate REAL,
		load_avg1 REAL,
		load_avg5 REAL,
		load_avg15 REAL,
		temperature REAL DEFAULT -1,
		swap_percent REAL DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS container_metrics (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
		container_id TEXT,
		container_name TEXT,
		cpu_percent REAL,
		memory_usage INTEGER,
		memory_limit INTEGER,
		network_rx INTEGER,
		network_tx INTEGER
	);

	CREATE TABLE IF NOT EXISTS alert_rules (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		metric TEXT NOT NULL,
		operator TEXT NOT NULL,
		threshold REAL NOT NULL,
		duration INTEGER DEFAULT 60,
		container_id TEXT DEFAULT '',
		container_name TEXT DEFAULT '',
		enabled INTEGER DEFAULT 1,
		webhook_url TEXT DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS alert_history (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		rule_id INTEGER,
		rule_name TEXT,
		triggered_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		resolved_at DATETIME,
		value REAL,
		message TEXT,
		status TEXT DEFAULT 'firing'
	);

	CREATE INDEX IF NOT EXISTS idx_system_metrics_ts ON system_metrics(timestamp);
	CREATE INDEX IF NOT EXISTS idx_container_metrics_ts ON container_metrics(timestamp);
	CREATE INDEX IF NOT EXISTS idx_container_metrics_id_ts ON container_metrics(container_id, timestamp);
	CREATE INDEX IF NOT EXISTS idx_alert_history_time ON alert_history(triggered_at);
	`

	if _, err := database.Exec(schema); err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	// Migration: add temperature column if not exists (for existing databases)
	database.Exec("ALTER TABLE system_metrics ADD COLUMN temperature REAL DEFAULT -1")

	// Migration: add swap_percent column if not exists
	database.Exec("ALTER TABLE system_metrics ADD COLUMN swap_percent REAL DEFAULT 0")

	// Migration: fix timestamp format (T...Z -> space-separated) to match SQLite datetime() format
	database.Exec("UPDATE system_metrics SET timestamp = REPLACE(REPLACE(timestamp, 'T', ' '), 'Z', '') WHERE timestamp LIKE '%T%Z'")
	database.Exec("UPDATE container_metrics SET timestamp = REPLACE(REPLACE(timestamp, 'T', ' '), 'Z', '') WHERE timestamp LIKE '%T%Z'")

	return database, nil
}

// writeSystemMetrics inserts a system metrics record with retry on SQLITE_BUSY
func writeSystemMetrics(cpuPercent, memPercent float64, memUsed, memTotal uint64, diskReadRate, diskWriteRate, netRxRate, netTxRate, loadAvg1, loadAvg5, loadAvg15, temperature, swapPercent float64) {
	if db == nil {
		return
	}
	err := writeWithRetry(func() error {
		_, err := db.Exec(`INSERT INTO system_metrics (timestamp, cpu_percent, mem_percent, mem_used, mem_total, disk_read_rate, disk_write_rate, net_rx_rate, net_tx_rate, load_avg1, load_avg5, load_avg15, temperature, swap_percent) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			time.Now().UTC().Format("2006-01-02 15:04:05"),
			cpuPercent, memPercent, memUsed, memTotal,
			diskReadRate, diskWriteRate, netRxRate, netTxRate,
			loadAvg1, loadAvg5, loadAvg15, temperature, swapPercent,
		)
		return err
	}, 3)
	if err != nil {
		log.Printf("Failed to write system metrics: %v", err)
	}
}

// writeContainerMetrics inserts a container metrics record with retry on SQLITE_BUSY
func writeContainerMetrics(containerID, containerName string, cpuPercent float64, memUsage, memLimit, netRx, netTx uint64) {
	if db == nil {
		return
	}
	err := writeWithRetry(func() error {
		_, err := db.Exec(`INSERT INTO container_metrics (timestamp, container_id, container_name, cpu_percent, memory_usage, memory_limit, network_rx, network_tx) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			time.Now().UTC().Format("2006-01-02 15:04:05"),
			containerID, containerName, cpuPercent, memUsage, memLimit, netRx, netTx,
		)
		return err
	}, 3)
	if err != nil {
		log.Printf("Failed to write container metrics: %v", err)
	}
}

// cleanOldData periodically removes data older than 30 days
func cleanOldData() {
	ticker := time.NewTicker(1 * time.Hour)
	go func() {
		for range ticker.C {
			if db == nil {
				continue
			}
			cutoff := time.Now().AddDate(0, 0, -30).UTC().Format("2006-01-02 15:04:05")
			db.Exec("DELETE FROM system_metrics WHERE timestamp < ?", cutoff)
			db.Exec("DELETE FROM container_metrics WHERE timestamp < ?", cutoff)
			db.Exec("DELETE FROM alert_history WHERE triggered_at < ?", cutoff)
			log.Println("Cleaned old data (>30 days)")
		}
	}()
}

// --- Time Range Query Handlers ---

// parseRange converts range string to duration and SQL time bucket format string
func parseRange(rangeStr string) (duration string, bucketSeconds int) {
	switch rangeStr {
	case "1m":
		return "-1 minute", 0 // 不降采样，前端做0.5秒插值
	case "1h":
		return "-1 hour", 60 // 60秒一个bucket
	case "12h":
		return "-12 hours", 600 // 10分钟一个bucket
	case "24h":
		return "-24 hours", 1200 // 20分钟一个bucket
	case "7d":
		return "-7 days", 7200 // 2小时一个bucket
	case "30d":
		return "-30 days", 28800 // 8小时一个bucket
	default:
		return "-1 hour", 60
	}
}

// handleMetricsSystem handles GET /api/metrics/system?range=1m|1h|12h|24h|7d|30d
func handleMetricsSystem(c *gin.Context) {
	if db == nil {
		c.JSON(503, gin.H{"error": "Database not available"})
		return
	}

	rangeStr := c.DefaultQuery("range", "1h")
	duration, bucketSeconds := parseRange(rangeStr)

	query := fmt.Sprintf(`
		SELECT 
			timestamp,
			cpu_percent,
			mem_percent,
			disk_read_rate,
			disk_write_rate,
			net_rx_rate,
			net_tx_rate,
			load_avg1,
			COALESCE(load_avg5, 0),
			COALESCE(load_avg15, 0),
			COALESCE(temperature, -1),
			COALESCE(swap_percent, 0)
		FROM system_metrics 
		WHERE timestamp > datetime('now', '%s')
		ORDER BY timestamp ASC
	`, duration)

	rows, err := db.Query(query)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Query failed: %v", err)})
		return
	}
	defer rows.Close()

	// Get current disk usage percent (static value, will be repeated for all data points)
	currentDiskUsedPercent := getOverallDiskUsedPercent()

	resp := SystemMetricsResponse{
		Timestamps:      make([]string, 0),
		CPU:             make([]float64, 0),
		Memory:          make([]float64, 0),
		DiskRead:        make([]float64, 0),
		DiskWrite:       make([]float64, 0),
		NetRx:           make([]float64, 0),
		NetTx:           make([]float64, 0),
		Load1:           make([]float64, 0),
		Load5:           make([]float64, 0),
		Load15:          make([]float64, 0),
		DiskUsedPercent: make([]float64, 0),
		Temperature:     make([]float64, 0),
		Swap:            make([]float64, 0),
	}

	var points []systemPoint
	for rows.Next() {
		var p systemPoint
		if err := rows.Scan(&p.ts, &p.cpu, &p.mem, &p.diskRead, &p.diskWrite, &p.netRx, &p.netTx, &p.load1, &p.load5, &p.load15, &p.temperature, &p.swap); err != nil {
			continue
		}
		p.diskUsedPercent = currentDiskUsedPercent
		points = append(points, p)
	}

	// Downsample
	if len(points) == 0 {
		c.JSON(200, resp)
		return
	}

	downsampled := downsampleSystemMetrics(points, bucketSeconds)
	for _, p := range downsampled {
		resp.Timestamps = append(resp.Timestamps, p.ts)
		resp.CPU = append(resp.CPU, roundFloat(p.cpu, 2))
		resp.Memory = append(resp.Memory, roundFloat(p.mem, 2))
		resp.DiskRead = append(resp.DiskRead, roundFloat(p.diskRead, 2))
		resp.DiskWrite = append(resp.DiskWrite, roundFloat(p.diskWrite, 2))
		resp.NetRx = append(resp.NetRx, roundFloat(p.netRx, 2))
		resp.NetTx = append(resp.NetTx, roundFloat(p.netTx, 2))
		resp.Load1 = append(resp.Load1, roundFloat(p.load1, 2))
		resp.Load5 = append(resp.Load5, roundFloat(p.load5, 2))
		resp.Load15 = append(resp.Load15, roundFloat(p.load15, 2))
		resp.DiskUsedPercent = append(resp.DiskUsedPercent, roundFloat(p.diskUsedPercent, 1))
		resp.Temperature = append(resp.Temperature, roundFloat(p.temperature, 1))
		resp.Swap = append(resp.Swap, roundFloat(p.swap, 1))
	}

	c.JSON(200, resp)
}

type systemPoint struct {
	ts              string
	cpu             float64
	mem             float64
	diskRead        float64
	diskWrite       float64
	netRx           float64
	netTx           float64
	load1           float64
	load5           float64
	load15          float64
	diskUsedPercent float64
	temperature     float64
	swap            float64
}

func downsampleSystemMetrics(points []systemPoint, bucketSeconds int) []systemPoint {
	if bucketSeconds <= 0 || len(points) == 0 {
		return points
	}

	var result []systemPoint
	var bucket []systemPoint
	var bucketStart time.Time

	for _, p := range points {
		t, err := time.Parse("2006-01-02 15:04:05", p.ts)
		if err != nil {
			t, err = time.Parse("2006-01-02T15:04:05Z", p.ts)
			if err != nil {
				continue
			}
		}

		if bucketStart.IsZero() {
			bucketStart = t
		}

		if t.Sub(bucketStart).Seconds() >= float64(bucketSeconds) {
			if len(bucket) > 0 {
				result = append(result, avgSystemBucket(bucket))
			}
			bucket = []systemPoint{p}
			bucketStart = t
		} else {
			bucket = append(bucket, p)
		}
	}
	if len(bucket) > 0 {
		result = append(result, avgSystemBucket(bucket))
	}
	return result
}

func avgSystemBucket(bucket []systemPoint) systemPoint {
	n := float64(len(bucket))
	var avg systemPoint
	avg.ts = bucket[len(bucket)/2].ts
	for _, p := range bucket {
		avg.cpu += p.cpu
		avg.mem += p.mem
		avg.diskRead += p.diskRead
		avg.diskWrite += p.diskWrite
		avg.netRx += p.netRx
		avg.netTx += p.netTx
		avg.load1 += p.load1
		avg.load5 += p.load5
		avg.load15 += p.load15
		avg.diskUsedPercent += p.diskUsedPercent
		avg.temperature += p.temperature
		avg.swap += p.swap
	}
	avg.cpu /= n
	avg.mem /= n
	avg.diskRead /= n
	avg.diskWrite /= n
	avg.netRx /= n
	avg.netTx /= n
	avg.load1 /= n
	avg.load5 /= n
	avg.load15 /= n
	avg.diskUsedPercent /= n
	avg.temperature /= n
	avg.swap /= n
	return avg
}

// handleMetricsContainers handles GET /api/metrics/containers?range=1m|1h|12h|24h|7d|30d
func handleMetricsContainers(c *gin.Context) {
	if db == nil {
		c.JSON(503, gin.H{"error": "Database not available"})
		return
	}

	rangeStr := c.DefaultQuery("range", "1h")
	duration, bucketSeconds := parseRange(rangeStr)

	// First get unique containers in range
	containerQuery := fmt.Sprintf(`
		SELECT DISTINCT container_id, container_name 
		FROM container_metrics 
		WHERE timestamp > datetime('now', '%s')
	`, duration)

	containerRows, err := db.Query(containerQuery)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Query failed: %v", err)})
		return
	}
	defer containerRows.Close()

	type containerInfo struct {
		id   string
		name string
	}
	var containers []containerInfo
	for containerRows.Next() {
		var ci containerInfo
		if err := containerRows.Scan(&ci.id, &ci.name); err != nil {
			continue
		}
		containers = append(containers, ci)
	}

	// Get timestamps from system metrics for alignment
	tsQuery := fmt.Sprintf(`
		SELECT DISTINCT timestamp FROM system_metrics 
		WHERE timestamp > datetime('now', '%s') 
		ORDER BY timestamp ASC
	`, duration)

	tsRows, err := db.Query(tsQuery)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Query failed: %v", err)})
		return
	}
	defer tsRows.Close()

	var allTimestamps []string
	for tsRows.Next() {
		var ts string
		if err := tsRows.Scan(&ts); err != nil {
			continue
		}
		allTimestamps = append(allTimestamps, ts)
	}

	// Downsample timestamps
	downsampledTS := downsampleTimestamps(allTimestamps, bucketSeconds)

	resp := ContainerMetricsResponse{
		Timestamps: downsampledTS,
		Containers: make([]ContainerMetricsItem, 0),
	}

	// For each container, get metrics
	for _, ci := range containers {
		metricsQuery := fmt.Sprintf(`
			SELECT timestamp, cpu_percent, memory_usage, COALESCE(network_rx, 0), COALESCE(network_tx, 0)
			FROM container_metrics 
			WHERE container_id = ? AND timestamp > datetime('now', '%s')
			ORDER BY timestamp ASC
		`, duration)

		mRows, err := db.Query(metricsQuery, ci.id)
		if err != nil {
			continue
		}

		var points []containerPoint
		for mRows.Next() {
			var p containerPoint
			var memUsage, netRx, netTx int64
			if err := mRows.Scan(&p.ts, &p.cpu, &memUsage, &netRx, &netTx); err != nil {
				continue
			}
			p.mem = float64(memUsage)
			p.netRx = float64(netRx)
			p.netTx = float64(netTx)
			points = append(points, p)
		}
		mRows.Close()

		// Downsample container metrics
		ds := downsampleContainerPoints(points, bucketSeconds)

		item := ContainerMetricsItem{
			ID:        ci.id,
			Name:      ci.name,
			CPU:       make([]float64, len(ds)),
			Memory:    make([]float64, len(ds)),
			NetworkRx: make([]float64, len(ds)),
			NetworkTx: make([]float64, len(ds)),
		}
		for i, p := range ds {
			item.CPU[i] = roundFloat(p.cpu, 2)
			item.Memory[i] = roundFloat(p.mem, 2)
			item.NetworkRx[i] = roundFloat(p.netRx, 2)
			item.NetworkTx[i] = roundFloat(p.netTx, 2)
		}
		resp.Containers = append(resp.Containers, item)
	}

	c.JSON(200, resp)
}

type containerPoint struct {
	ts    string
	cpu   float64
	mem   float64
	netRx float64
	netTx float64
}

func downsampleContainerPoints(points []containerPoint, bucketSeconds int) []containerPoint {
	if bucketSeconds <= 0 || len(points) == 0 {
		return points
	}

	var result []containerPoint
	var bucket []containerPoint
	var bucketStart time.Time

	for _, p := range points {
		t, err := time.Parse("2006-01-02 15:04:05", p.ts)
		if err != nil {
			t, err = time.Parse("2006-01-02T15:04:05Z", p.ts)
			if err != nil {
				continue
			}
		}

		if bucketStart.IsZero() {
			bucketStart = t
		}

		if t.Sub(bucketStart).Seconds() >= float64(bucketSeconds) {
			if len(bucket) > 0 {
				result = append(result, avgContainerBucket(bucket))
			}
			bucket = []containerPoint{p}
			bucketStart = t
		} else {
			bucket = append(bucket, p)
		}
	}
	if len(bucket) > 0 {
		result = append(result, avgContainerBucket(bucket))
	}
	return result
}

func avgContainerBucket(bucket []containerPoint) containerPoint {
	n := float64(len(bucket))
	var avg containerPoint
	avg.ts = bucket[len(bucket)/2].ts
	for _, p := range bucket {
		avg.cpu += p.cpu
		avg.mem += p.mem
		avg.netRx += p.netRx
		avg.netTx += p.netTx
	}
	avg.cpu /= n
	avg.mem /= n
	avg.netRx /= n
	avg.netTx /= n
	return avg
}

func downsampleTimestamps(timestamps []string, bucketSeconds int) []string {
	if bucketSeconds <= 0 || len(timestamps) == 0 {
		return timestamps
	}

	var result []string
	var bucketStart time.Time

	for _, ts := range timestamps {
		t, err := time.Parse("2006-01-02 15:04:05", ts)
		if err != nil {
			t, err = time.Parse("2006-01-02T15:04:05Z", ts)
			if err != nil {
				continue
			}
		}

		if bucketStart.IsZero() {
			bucketStart = t
			result = append(result, ts)
			continue
		}

		if t.Sub(bucketStart).Seconds() >= float64(bucketSeconds) {
			result = append(result, ts)
			bucketStart = t
		}
	}
	return result
}

// handleMetricsContainer handles GET /api/metrics/container/:id?range=1m|1h|12h|24h|7d|30d
func handleMetricsContainer(c *gin.Context) {
	if db == nil {
		c.JSON(503, gin.H{"error": "Database not available"})
		return
	}

	containerID := c.Param("id")
	rangeStr := c.DefaultQuery("range", "1h")
	duration, bucketSeconds := parseRange(rangeStr)

	query := fmt.Sprintf(`
		SELECT timestamp, cpu_percent, memory_usage, network_rx, network_tx
		FROM container_metrics 
		WHERE container_id = ? AND timestamp > datetime('now', '%s')
		ORDER BY timestamp ASC
	`, duration)

	rows, err := db.Query(query, containerID)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Query failed: %v", err)})
		return
	}
	defer rows.Close()

	var points []singleContainerPoint
	for rows.Next() {
		var p singleContainerPoint
		var memUsage, netRx, netTx int64
		if err := rows.Scan(&p.ts, &p.cpu, &memUsage, &netRx, &netTx); err != nil {
			continue
		}
		p.mem = float64(memUsage)
		p.netRx = float64(netRx)
		p.netTx = float64(netTx)
		points = append(points, p)
	}

	// Downsample
	resp := SingleContainerMetricsResponse{
		Timestamps: make([]string, 0),
		CPU:        make([]float64, 0),
		Memory:     make([]float64, 0),
		NetworkRx:  make([]float64, 0),
		NetworkTx:  make([]float64, 0),
	}

	if len(points) == 0 {
		c.JSON(200, resp)
		return
	}

	ds := downsampleSingleContainer(points, bucketSeconds)
	for _, p := range ds {
		resp.Timestamps = append(resp.Timestamps, p.ts)
		resp.CPU = append(resp.CPU, roundFloat(p.cpu, 2))
		resp.Memory = append(resp.Memory, p.mem)
		resp.NetworkRx = append(resp.NetworkRx, p.netRx)
		resp.NetworkTx = append(resp.NetworkTx, p.netTx)
	}

	c.JSON(200, resp)
}

type singleContainerPoint struct {
	ts    string
	cpu   float64
	mem   float64
	netRx float64
	netTx float64
}

func downsampleSingleContainer(points []singleContainerPoint, bucketSeconds int) []singleContainerPoint {
	if bucketSeconds <= 0 || len(points) == 0 {
		return points
	}

	var result []singleContainerPoint
	var bucket []singleContainerPoint
	var bucketStart time.Time

	for _, p := range points {
		t, err := time.Parse("2006-01-02 15:04:05", p.ts)
		if err != nil {
			t, err = time.Parse("2006-01-02T15:04:05Z", p.ts)
			if err != nil {
				continue
			}
		}

		if bucketStart.IsZero() {
			bucketStart = t
		}

		if t.Sub(bucketStart).Seconds() >= float64(bucketSeconds) {
			if len(bucket) > 0 {
				result = append(result, avgSingleContainerBucket(bucket))
			}
			bucket = []singleContainerPoint{p}
			bucketStart = t
		} else {
			bucket = append(bucket, p)
		}
	}
	if len(bucket) > 0 {
		result = append(result, avgSingleContainerBucket(bucket))
	}
	return result
}

func avgSingleContainerBucket(bucket []singleContainerPoint) singleContainerPoint {
	n := float64(len(bucket))
	var avg singleContainerPoint
	avg.ts = bucket[len(bucket)/2].ts
	for _, p := range bucket {
		avg.cpu += p.cpu
		avg.mem += p.mem
		avg.netRx += p.netRx
		avg.netTx += p.netTx
	}
	avg.cpu /= n
	avg.mem /= n
	avg.netRx /= n
	avg.netTx /= n
	return avg
}

// getLatestSystemMetricValue gets the latest value for a system metric from db
func getLatestSystemMetricValue(metric string, durationSec int) (float64, bool) {
	if db == nil {
		return 0, false
	}

	var col string
	switch metric {
	case "system_cpu":
		col = "cpu_percent"
	case "system_memory":
		col = "mem_percent"
	case "system_disk":
		// For disk we use a different approach
		return float64(getOverallDiskUsedPercent()), true
	default:
		return 0, false
	}

	query := fmt.Sprintf(`SELECT AVG(%s) FROM system_metrics WHERE timestamp > datetime('now', '-%d seconds')`, col, durationSec)
	var val sql.NullFloat64
	err := db.QueryRow(query).Scan(&val)
	if err != nil || !val.Valid {
		return 0, false
	}
	return val.Float64, true
}

// getLatestContainerMetricValue gets the latest value for a container metric
func getLatestContainerMetricValue(metric, containerID string, durationSec int) (float64, bool) {
	if db == nil {
		return 0, false
	}

	var col string
	switch metric {
	case "container_cpu":
		col = "cpu_percent"
	case "container_memory":
		col = "CAST(memory_usage AS REAL) * 100.0 / NULLIF(memory_limit, 0)"
	default:
		return 0, false
	}

	query := fmt.Sprintf(`SELECT AVG(%s) FROM container_metrics WHERE container_id = ? AND timestamp > datetime('now', '-%d seconds')`, col, durationSec)
	var val sql.NullFloat64
	err := db.QueryRow(query, containerID).Scan(&val)
	if err != nil || !val.Valid {
		return 0, false
	}
	return val.Float64, true
}

// getDBPath returns the database file path from env or default
func getDBPath() string {
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "./data/docker-eye.db"
	}
	return path
}

// formatBytes helper used by alerts
func formatBytes(b uint64) string {
	const unit = 1024
	if b < unit {
		return strconv.FormatUint(b, 10) + " B"
	}
	div, exp := uint64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

package main

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"strings"

	"github.com/docker/docker/client"
	"github.com/gin-gonic/gin"
)

//go:embed web
var webFiles embed.FS

var dockerClient *client.Client

func main() {
	port := getEnv("PORT", "3000")
	devMode := getEnv("DEV", "") == "true"

	// Initialize Docker client
	var err error
	dockerClient, err = client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		fmt.Printf("Warning: Failed to create Docker client: %v\n", err)
		fmt.Println("API endpoints will return errors until Docker is available.")
	}

	// Initialize Database
	dbPath := getDBPath()
	db, err = initDB(dbPath)
	if err != nil {
		fmt.Printf("Warning: Failed to initialize database: %v\n", err)
		fmt.Println("Metrics persistence will be disabled.")
	} else {
		fmt.Printf("Database initialized at %s\n", dbPath)
		// Start background data cleanup
		cleanOldData()
	}

	// Start metrics collector (writes to DB every second)
	startMetricsCollector()

	// Start alert evaluation engine
	startAlertEngine()

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// CORS middleware
	r.Use(corsMiddleware())

	// API routes
	api := r.Group("/api")
	{
		// Existing routes
		api.GET("/stats", handleStats)
		api.GET("/stats/stream", handleStatsStream)
		api.GET("/containers", handleContainers)
		api.GET("/containers/:id/stats", handleContainerStats)
		api.GET("/images", handleImages)
		api.GET("/logs/:id", handleLogs)
		api.GET("/logs/:id/stream", handleLogsStream)
		api.POST("/containers/:id/start", handleContainerStart)
		api.POST("/containers/:id/stop", handleContainerStop)
		api.POST("/containers/:id/restart", handleContainerRestart)
		api.POST("/containers/group/:project/start", handleGroupStart)
		api.POST("/containers/group/:project/stop", handleGroupStop)
		api.POST("/containers/group/:project/restart", handleGroupRestart)
		api.GET("/system/disks", handleSystemDisks)
		api.GET("/system/network", handleSystemNetwork)
		api.GET("/system/info", handleSystemInfo)

		// Metrics history routes
		api.GET("/metrics/system", handleMetricsSystem)
		api.GET("/metrics/containers", handleMetricsContainers)
		api.GET("/metrics/container/:id", handleMetricsContainer)

		// Alert routes
		api.GET("/alerts/rules", handleGetAlertRules)
		api.POST("/alerts/rules", handleCreateAlertRule)
		api.PUT("/alerts/rules/:id", handleUpdateAlertRule)
		api.DELETE("/alerts/rules/:id", handleDeleteAlertRule)
		api.GET("/alerts/history", handleGetAlertHistory)
	}

	// Serve static web files (skip in dev mode)
	if !devMode {
		r.NoRoute(serveWeb)
	}

	fmt.Printf("Docker Eye starting on port %s...\n", port)
	if devMode {
		fmt.Println("Running in DEV mode - static file serving disabled")
	}
	fmt.Printf("Visit http://localhost:%s\n", port)

	if err := r.Run(":" + port); err != nil {
		fmt.Printf("Failed to start: %v\n", err)
		os.Exit(1)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func serveWeb(c *gin.Context) {
	path := c.Request.URL.Path
	// Try to serve the exact file
	filePath := "web/dist" + path
	data, err := webFiles.ReadFile(filePath)
	if err == nil {
		contentType := getContentType(path)
		c.Data(200, contentType, data)
		return
	}
	// SPA fallback: serve index.html
	data, err = webFiles.ReadFile("web/dist/index.html")
	if err != nil {
		c.String(404, "Web files not found")
		return
	}
	c.Data(200, "text/html; charset=utf-8", data)
}

func getContentType(path string) string {
	switch {
	case strings.HasSuffix(path, ".html"):
		return "text/html; charset=utf-8"
	case strings.HasSuffix(path, ".css"):
		return "text/css; charset=utf-8"
	case strings.HasSuffix(path, ".js"):
		return "application/javascript; charset=utf-8"
	case strings.HasSuffix(path, ".json"):
		return "application/json; charset=utf-8"
	case strings.HasSuffix(path, ".svg"):
		return "image/svg+xml"
	case strings.HasSuffix(path, ".png"):
		return "image/png"
	case strings.HasSuffix(path, ".ico"):
		return "image/x-icon"
	default:
		return "application/octet-stream"
	}
}

// embeddedStaticFS returns an http.FileSystem from the embedded files
func embeddedStaticFS() http.FileSystem {
	subFS, err := fs.Sub(webFiles, "web/dist")
	if err != nil {
		return http.FS(webFiles)
	}
	return http.FS(subFS)
}

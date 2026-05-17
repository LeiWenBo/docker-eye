package main

import "time"

// --- Rate tracking state ---

type ioSnapshot struct {
	diskReadBytes  uint64
	diskWriteBytes uint64
	netRxBytes     uint64
	netTxBytes     uint64
	timestamp      time.Time
}

type ifaceSnapshot struct {
	rxBytes   uint64
	txBytes   uint64
	timestamp time.Time
}

type containerNetSnapshot struct {
	rxBytes   uint64
	txBytes   uint64
	timestamp time.Time
}

// --- API Response Types ---

// SystemMetricsResponse is the response for GET /api/metrics/system
type SystemMetricsResponse struct {
	Timestamps      []string  `json:"timestamps"`
	CPU             []float64 `json:"cpu"`
	Memory          []float64 `json:"memory"`
	DiskRead        []float64 `json:"diskRead"`
	DiskWrite       []float64 `json:"diskWrite"`
	NetRx           []float64 `json:"netRx"`
	NetTx           []float64 `json:"netTx"`
	Load1           []float64 `json:"load1"`
	Load5           []float64 `json:"load5"`
	Load15          []float64 `json:"load15"`
	DiskUsedPercent []float64 `json:"diskUsedPercent"`
	Temperature     []float64 `json:"temperature"`
	Swap            []float64 `json:"swap"`
}

// ContainerMetricsItem represents a single container's metrics data
type ContainerMetricsItem struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CPU       []float64 `json:"cpu"`
	Memory    []float64 `json:"memory"`
	NetworkRx []float64 `json:"networkRx"`
	NetworkTx []float64 `json:"networkTx"`
}

// ContainerMetricsResponse is the response for GET /api/metrics/containers
type ContainerMetricsResponse struct {
	Timestamps []string               `json:"timestamps"`
	Containers []ContainerMetricsItem `json:"containers"`
}

// SingleContainerMetricsResponse is the response for GET /api/metrics/container/:id
type SingleContainerMetricsResponse struct {
	Timestamps []string  `json:"timestamps"`
	CPU        []float64 `json:"cpu"`
	Memory     []float64 `json:"memory"`
	NetworkRx  []float64 `json:"networkRx"`
	NetworkTx  []float64 `json:"networkTx"`
}

// --- Alert Types ---

// AlertRule represents an alert rule
type AlertRule struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Metric        string    `json:"metric"`
	Operator      string    `json:"operator"`
	Threshold     float64   `json:"threshold"`
	Duration      int       `json:"duration"`
	ContainerID   string    `json:"containerId"`
	ContainerName string    `json:"containerName"`
	Enabled       bool      `json:"enabled"`
	WebhookURL    string    `json:"webhookUrl"`
	CreatedAt     time.Time `json:"createdAt"`
}

// AlertRuleRequest is the request body for creating/updating an alert rule
type AlertRuleRequest struct {
	Name          string  `json:"name"`
	Metric        string  `json:"metric"`
	Operator      string  `json:"operator"`
	Threshold     float64 `json:"threshold"`
	Duration      int     `json:"duration"`
	ContainerID   string  `json:"containerId"`
	ContainerName string  `json:"containerName"`
	Enabled       *bool   `json:"enabled"`
	WebhookURL    string  `json:"webhookUrl"`
}

// AlertHistory represents an alert history record
type AlertHistory struct {
	ID          int64      `json:"id"`
	RuleID      int64      `json:"ruleId"`
	RuleName    string     `json:"ruleName"`
	TriggeredAt time.Time  `json:"triggeredAt"`
	ResolvedAt  *time.Time `json:"resolvedAt"`
	Value       float64    `json:"value"`
	Message     string     `json:"message"`
	Status      string     `json:"status"`
}

// ContainerInfo represents a container's info including compose metadata
type ContainerInfo struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	Image             string  `json:"image"`
	Status            string  `json:"status"`
	State             string  `json:"state"`
	CPU               float64 `json:"cpu"`
	Memory            uint64  `json:"memory"`
	MemoryLimit       uint64  `json:"memoryLimit"`
	NetworkRx         float64 `json:"networkRx"` // 接收速率 bytes/s
	NetworkTx         float64 `json:"networkTx"` // 发送速率 bytes/s
	Created           string  `json:"created"`
	ComposeProject    string  `json:"composeProject"`
	ComposeWorkingDir string  `json:"composeWorkingDir"`
	ComposeService    string  `json:"composeService"`
}

// WebhookPayload is the JSON payload sent to webhook URLs
type WebhookPayload struct {
	Status       string  `json:"status"`
	AlertName    string  `json:"alertName"`
	Metric       string  `json:"metric"`
	CurrentValue float64 `json:"currentValue"`
	Threshold    float64 `json:"threshold"`
	Message      string  `json:"message"`
	TriggeredAt  string  `json:"triggeredAt"`
}

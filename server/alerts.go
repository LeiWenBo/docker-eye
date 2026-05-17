package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// --- Alert Rule CRUD Handlers ---

// handleGetAlertRules handles GET /api/alerts/rules
func handleGetAlertRules(c *gin.Context) {
	if db == nil {
		c.JSON(503, gin.H{"error": "Database not available"})
		return
	}

	rows, err := db.Query(`SELECT id, name, metric, operator, threshold, duration, container_id, container_name, enabled, webhook_url, created_at FROM alert_rules ORDER BY id DESC`)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Query failed: %v", err)})
		return
	}
	defer rows.Close()

	rules := make([]AlertRule, 0)
	for rows.Next() {
		var r AlertRule
		var enabled int
		var createdAt string
		if err := rows.Scan(&r.ID, &r.Name, &r.Metric, &r.Operator, &r.Threshold, &r.Duration, &r.ContainerID, &r.ContainerName, &enabled, &r.WebhookURL, &createdAt); err != nil {
			continue
		}
		r.Enabled = enabled == 1
		r.CreatedAt, _ = time.Parse("2006-01-02T15:04:05Z", createdAt)
		if r.CreatedAt.IsZero() {
			r.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
		}
		rules = append(rules, r)
	}

	c.JSON(200, rules)
}

// handleCreateAlertRule handles POST /api/alerts/rules
func handleCreateAlertRule(c *gin.Context) {
	if db == nil {
		c.JSON(503, gin.H{"error": "Database not available"})
		return
	}

	var req AlertRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": fmt.Sprintf("Invalid request: %v", err)})
		return
	}

	if req.Name == "" || req.Metric == "" || req.Operator == "" {
		c.JSON(400, gin.H{"error": "name, metric, and operator are required"})
		return
	}

	// Validate metric
	validMetrics := map[string]bool{
		"system_cpu": true, "system_memory": true, "system_disk": true,
		"container_cpu": true, "container_memory": true,
	}
	if !validMetrics[req.Metric] {
		c.JSON(400, gin.H{"error": "Invalid metric. Must be one of: system_cpu, system_memory, system_disk, container_cpu, container_memory"})
		return
	}

	// Validate operator
	validOps := map[string]bool{">": true, "<": true, ">=": true, "<=": true}
	if !validOps[req.Operator] {
		c.JSON(400, gin.H{"error": "Invalid operator. Must be one of: >, <, >=, <="})
		return
	}

	enabled := 1
	if req.Enabled != nil && !*req.Enabled {
		enabled = 0
	}

	duration := req.Duration
	if duration <= 0 {
		duration = 60
	}

	result, err := db.Exec(`INSERT INTO alert_rules (name, metric, operator, threshold, duration, container_id, container_name, enabled, webhook_url) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.Name, req.Metric, req.Operator, req.Threshold, duration, req.ContainerID, req.ContainerName, enabled, req.WebhookURL,
	)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Failed to create rule: %v", err)})
		return
	}

	id, _ := result.LastInsertId()
	c.JSON(201, gin.H{"id": id, "message": "Alert rule created successfully"})
}

// handleUpdateAlertRule handles PUT /api/alerts/rules/:id
func handleUpdateAlertRule(c *gin.Context) {
	if db == nil {
		c.JSON(503, gin.H{"error": "Database not available"})
		return
	}

	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid rule ID"})
		return
	}

	var req AlertRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": fmt.Sprintf("Invalid request: %v", err)})
		return
	}

	enabled := 1
	if req.Enabled != nil && !*req.Enabled {
		enabled = 0
	}

	duration := req.Duration
	if duration <= 0 {
		duration = 60
	}

	_, err = db.Exec(`UPDATE alert_rules SET name=?, metric=?, operator=?, threshold=?, duration=?, container_id=?, container_name=?, enabled=?, webhook_url=? WHERE id=?`,
		req.Name, req.Metric, req.Operator, req.Threshold, duration, req.ContainerID, req.ContainerName, enabled, req.WebhookURL, id,
	)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Failed to update rule: %v", err)})
		return
	}

	c.JSON(200, gin.H{"message": "Alert rule updated successfully"})
}

// handleDeleteAlertRule handles DELETE /api/alerts/rules/:id
func handleDeleteAlertRule(c *gin.Context) {
	if db == nil {
		c.JSON(503, gin.H{"error": "Database not available"})
		return
	}

	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid rule ID"})
		return
	}

	_, err = db.Exec("DELETE FROM alert_rules WHERE id=?", id)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Failed to delete rule: %v", err)})
		return
	}

	c.JSON(200, gin.H{"message": "Alert rule deleted successfully"})
}

// handleGetAlertHistory handles GET /api/alerts/history?limit=50
func handleGetAlertHistory(c *gin.Context) {
	if db == nil {
		c.JSON(503, gin.H{"error": "Database not available"})
		return
	}

	limitStr := c.DefaultQuery("limit", "50")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}

	rows, err := db.Query(`SELECT id, rule_id, rule_name, triggered_at, resolved_at, value, message, status FROM alert_history ORDER BY triggered_at DESC LIMIT ?`, limit)
	if err != nil {
		c.JSON(500, gin.H{"error": fmt.Sprintf("Query failed: %v", err)})
		return
	}
	defer rows.Close()

	history := make([]AlertHistory, 0)
	for rows.Next() {
		var h AlertHistory
		var triggeredAt string
		var resolvedAt sql.NullString
		if err := rows.Scan(&h.ID, &h.RuleID, &h.RuleName, &triggeredAt, &resolvedAt, &h.Value, &h.Message, &h.Status); err != nil {
			continue
		}
		h.TriggeredAt, _ = time.Parse("2006-01-02T15:04:05Z", triggeredAt)
		if h.TriggeredAt.IsZero() {
			h.TriggeredAt, _ = time.Parse("2006-01-02 15:04:05", triggeredAt)
		}
		if resolvedAt.Valid {
			t, _ := time.Parse("2006-01-02T15:04:05Z", resolvedAt.String)
			if t.IsZero() {
				t, _ = time.Parse("2006-01-02 15:04:05", resolvedAt.String)
			}
			if !t.IsZero() {
				h.ResolvedAt = &t
			}
		}
		history = append(history, h)
	}

	c.JSON(200, history)
}

// --- Alert Evaluation Engine ---

// startAlertEngine starts the background alert evaluation loop
func startAlertEngine() {
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if db == nil {
				continue
			}
			evaluateRules()
		}
	}()
}

// evaluateRules checks all enabled rules and triggers/resolves alerts
func evaluateRules() {
	rows, err := db.Query(`SELECT id, name, metric, operator, threshold, duration, container_id, container_name, webhook_url FROM alert_rules WHERE enabled = 1`)
	if err != nil {
		log.Printf("Alert engine: failed to query rules: %v", err)
		return
	}
	defer rows.Close()

	type rule struct {
		id            int64
		name          string
		metric        string
		operator      string
		threshold     float64
		duration      int
		containerID   string
		containerName string
		webhookURL    string
	}

	var rules []rule
	for rows.Next() {
		var r rule
		if err := rows.Scan(&r.id, &r.name, &r.metric, &r.operator, &r.threshold, &r.duration, &r.containerID, &r.containerName, &r.webhookURL); err != nil {
			continue
		}
		rules = append(rules, r)
	}

	for _, r := range rules {
		var currentValue float64
		var ok bool

		switch r.metric {
		case "system_cpu", "system_memory", "system_disk":
			currentValue, ok = getLatestSystemMetricValue(r.metric, r.duration)
		case "container_cpu", "container_memory":
			if r.containerID == "" {
				continue
			}
			currentValue, ok = getLatestContainerMetricValue(r.metric, r.containerID, r.duration)
		default:
			continue
		}

		if !ok {
			continue
		}

		triggered := evaluateCondition(currentValue, r.operator, r.threshold)

		// Check if there's an existing firing alert for this rule
		var existingID int64
		var existingStatus string
		err := db.QueryRow(`SELECT id, status FROM alert_history WHERE rule_id = ? ORDER BY triggered_at DESC LIMIT 1`, r.id).Scan(&existingID, &existingStatus)

		if triggered {
			if err == sql.ErrNoRows || existingStatus == "resolved" {
				// Create new alert
				msg := fmt.Sprintf("%s is %.1f%%, exceeds threshold %.1f%%", r.name, currentValue, r.threshold)
				db.Exec(`INSERT INTO alert_history (rule_id, rule_name, value, message, status) VALUES (?, ?, ?, ?, 'firing')`,
					r.id, r.name, currentValue, msg)

				// Send webhook
				if r.webhookURL != "" {
					sendWebhook(r.webhookURL, WebhookPayload{
						Status:       "firing",
						AlertName:    r.name,
						Metric:       r.metric,
						CurrentValue: roundFloat(currentValue, 2),
						Threshold:    r.threshold,
						Message:      msg,
						TriggeredAt:  time.Now().UTC().Format(time.RFC3339),
					})
				}
			}
		} else {
			// Condition no longer met - resolve if currently firing
			if err == nil && existingStatus == "firing" {
				resolvedAt := time.Now().UTC().Format("2006-01-02T15:04:05Z")
				db.Exec(`UPDATE alert_history SET status = 'resolved', resolved_at = ? WHERE id = ?`, resolvedAt, existingID)

				// Send resolved webhook
				if r.webhookURL != "" {
					msg := fmt.Sprintf("%s recovered to %.1f%%, below threshold %.1f%%", r.name, currentValue, r.threshold)
					sendWebhook(r.webhookURL, WebhookPayload{
						Status:       "resolved",
						AlertName:    r.name,
						Metric:       r.metric,
						CurrentValue: roundFloat(currentValue, 2),
						Threshold:    r.threshold,
						Message:      msg,
						TriggeredAt:  time.Now().UTC().Format(time.RFC3339),
					})
				}
			}
		}
	}
}

// evaluateCondition checks if value meets the condition
func evaluateCondition(value float64, operator string, threshold float64) bool {
	switch operator {
	case ">":
		return value > threshold
	case "<":
		return value < threshold
	case ">=":
		return value >= threshold
	case "<=":
		return value <= threshold
	default:
		return false
	}
}

// sendWebhook sends a webhook notification
func sendWebhook(url string, payload WebhookPayload) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Alert webhook: failed to marshal payload: %v", err)
		return
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		log.Printf("Alert webhook: failed to send to %s: %v", url, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		log.Printf("Alert webhook: received status %d from %s", resp.StatusCode, url)
	}
}

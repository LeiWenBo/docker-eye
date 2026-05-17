<template>
  <div class="alerts-page">
    <!-- Rules Section -->
    <div class="section">
      <div class="section-header">
        <h2 class="section-title">告警规则</h2>
        <button class="primary-btn" @click="openCreateModal">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="14" height="14"><line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/></svg>
          新建规则
        </button>
      </div>
      <div class="rules-list">
        <div class="rules-header">
          <span class="col col-name">规则名称</span>
          <span class="col col-condition">条件</span>
          <span class="col col-duration">持续时间</span>
          <span class="col col-status">状态</span>
          <span class="col col-actions">操作</span>
        </div>
        <div v-for="rule in rules" :key="rule.id" class="rule-row">
          <span class="col col-name">{{ rule.name }}</span>
          <span class="col col-condition">
            <span class="condition-badge">{{ getMetricLabel(rule.metric) }} {{ rule.operator }} {{ rule.threshold }}%</span>
            <span v-if="rule.containerName" class="container-tag">{{ rule.containerName }}</span>
          </span>
          <span class="col col-duration">{{ rule.duration }}s</span>
          <span class="col col-status">
            <button class="toggle-switch" :class="{ on: rule.enabled }" @click="toggleRule(rule)">
              <span class="toggle-knob"></span>
            </button>
          </span>
          <span class="col col-actions">
            <button class="icon-btn" title="编辑" @click="openEditModal(rule)">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="14" height="14"><path d="M11 4H4a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2v-7"/><path d="M18.5 2.5a2.121 2.121 0 0 1 3 3L12 15l-4 1 1-4 9.5-9.5z"/></svg>
            </button>
            <button class="icon-btn danger" title="删除" @click="deleteRule(rule.id)">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="14" height="14"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>
            </button>
          </span>
        </div>
        <div v-if="rules.length === 0" class="empty-state">暂无告警规则</div>
      </div>
    </div>

    <!-- History Section -->
    <div class="section">
      <div class="section-header">
        <h2 class="section-title">告警历史</h2>
      </div>
      <div class="history-list">
        <div v-for="alert in alertHistory" :key="alert.id" class="history-row" :class="alert.status">
          <span class="history-status-icon">
            <span v-if="alert.status === 'firing'" class="dot firing"></span>
            <span v-else class="dot resolved"></span>
          </span>
          <span class="history-name">{{ alert.ruleName }}</span>
          <span class="history-value">{{ alert.value.toFixed(1) }}%</span>
          <span class="history-time">{{ formatTime(alert.triggeredAt) }}</span>
          <span class="history-badge" :class="alert.status">{{ alert.status === 'firing' ? '触发中' : '已恢复' }}</span>
        </div>
        <div v-if="alertHistory.length === 0" class="empty-state">暂无告警记录</div>
      </div>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
      <div class="modal">
        <div class="modal-header">
          <h3>{{ editingRule ? '编辑告警规则' : '新建告警规则' }}</h3>
          <button class="close-btn" @click="showModal = false">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="18" height="18"><line x1="18" y1="6" x2="6" y2="18"/><line x1="6" y1="6" x2="18" y2="18"/></svg>
          </button>
        </div>
        <div class="modal-body">
          <div class="form-group">
            <label>规则名称</label>
            <input v-model="form.name" type="text" placeholder="例如：CPU 使用率过高" class="form-input" />
          </div>
          <div class="form-group">
            <label>指标</label>
            <select v-model="form.metric" class="form-select">
              <option value="system_cpu">系统 CPU</option>
              <option value="system_memory">系统内存</option>
              <option value="system_disk">系统磁盘</option>
              <option value="container_cpu">容器 CPU</option>
              <option value="container_memory">容器内存</option>
            </select>
          </div>
          <div v-if="form.metric.startsWith('container_')" class="form-group">
            <label>容器</label>
            <select v-model="form.containerID" class="form-select">
              <option value="">选择容器...</option>
              <option v-for="c in containers" :key="c.id" :value="c.id">{{ c.name }}</option>
            </select>
          </div>
          <div class="form-row">
            <div class="form-group">
              <label>条件</label>
              <select v-model="form.operator" class="form-select">
                <option value=">">></option>
                <option value="<">&lt;</option>
                <option value=">=">>=</option>
                <option value="<=">&lt;=</option>
              </select>
            </div>
            <div class="form-group">
              <label>阈值 (%)</label>
              <input v-model.number="form.threshold" type="number" min="0" max="100" class="form-input" />
            </div>
            <div class="form-group">
              <label>持续 (秒)</label>
              <input v-model.number="form.duration" type="number" min="0" class="form-input" />
            </div>
          </div>
          <div class="form-group">
            <label>Webhook URL</label>
            <input v-model="form.webhookUrl" type="text" placeholder="https://..." class="form-input" />
          </div>
          <div class="form-group checkbox-group">
            <label class="checkbox-label">
              <input type="checkbox" v-model="form.enabled" />
              <span>启用</span>
            </label>
          </div>
        </div>
        <div class="modal-footer">
          <button class="cancel-btn" @click="showModal = false">取消</button>
          <button class="save-btn" @click="saveRule">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useContainerStore } from '../stores/containers'

interface AlertRule {
  id: number
  name: string
  metric: string
  operator: string
  threshold: number
  duration: number
  containerID?: string
  containerName?: string
  enabled: boolean
  webhookUrl: string
  createdAt: string
}

interface AlertHistoryItem {
  id: number
  ruleId: number
  ruleName: string
  triggeredAt: string
  resolvedAt: string | null
  value: number
  message: string
  status: string
}

const store = useContainerStore()
const containers = ref(store.containers)

const rules = ref<AlertRule[]>([])
const alertHistory = ref<AlertHistoryItem[]>([])
const showModal = ref(false)
const editingRule = ref<AlertRule | null>(null)

const form = ref({
  name: '',
  metric: 'system_cpu',
  operator: '>',
  threshold: 80,
  duration: 300,
  containerID: '',
  webhookUrl: '',
  enabled: true
})

function getMetricLabel(metric: string): string {
  const map: Record<string, string> = {
    system_cpu: '系统 CPU',
    system_memory: '系统内存',
    system_disk: '系统磁盘',
    container_cpu: '容器 CPU',
    container_memory: '容器内存'
  }
  return map[metric] || metric
}

function formatTime(ts: string): string {
  if (!ts) return '-'
  return new Date(ts).toLocaleString('zh-CN', { hour12: false })
}

function openCreateModal() {
  editingRule.value = null
  form.value = { name: '', metric: 'system_cpu', operator: '>', threshold: 80, duration: 300, containerID: '', webhookUrl: '', enabled: true }
  showModal.value = true
}

function openEditModal(rule: AlertRule) {
  editingRule.value = rule
  form.value = {
    name: rule.name,
    metric: rule.metric,
    operator: rule.operator,
    threshold: rule.threshold,
    duration: rule.duration,
    containerID: rule.containerID || '',
    webhookUrl: rule.webhookUrl,
    enabled: rule.enabled
  }
  showModal.value = true
}

async function saveRule() {
  const body = {
    name: form.value.name,
    metric: form.value.metric,
    operator: form.value.operator,
    threshold: form.value.threshold,
    duration: form.value.duration,
    containerID: form.value.metric.startsWith('container_') ? form.value.containerID : undefined,
    webhookUrl: form.value.webhookUrl,
    enabled: form.value.enabled
  }

  try {
    if (editingRule.value) {
      await fetch(`/api/alerts/rules/${editingRule.value.id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body)
      })
    } else {
      await fetch('/api/alerts/rules', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body)
      })
    }
    showModal.value = false
    await fetchRules()
  } catch (e) {
    console.error('Failed to save rule:', e)
  }
}

async function deleteRule(id: number) {
  if (!confirm('确定删除该规则？')) return
  try {
    await fetch(`/api/alerts/rules/${id}`, { method: 'DELETE' })
    await fetchRules()
  } catch (e) {
    console.error('Failed to delete rule:', e)
  }
}

async function toggleRule(rule: AlertRule) {
  try {
    await fetch(`/api/alerts/rules/${rule.id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ...rule, enabled: !rule.enabled })
    })
    await fetchRules()
  } catch (e) {
    console.error('Failed to toggle rule:', e)
  }
}

async function fetchRules() {
  try {
    const res = await fetch('/api/alerts/rules')
    if (res.ok) {
      const data = await res.json()
      rules.value = data.rules || []
    }
  } catch (e) {
    console.error('Failed to fetch rules:', e)
  }
}

async function fetchHistory() {
  try {
    const res = await fetch('/api/alerts/history?limit=50')
    if (res.ok) {
      const data = await res.json()
      alertHistory.value = data.alerts || []
    }
  } catch (e) {
    console.error('Failed to fetch alert history:', e)
  }
}

onMounted(async () => {
  await store.fetchContainers()
  containers.value = store.containers
  await Promise.all([fetchRules(), fetchHistory()])
})
</script>

<style scoped>
.alerts-page {
  padding: 24px;
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.section {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.section-title {
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
}

.primary-btn {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 14px;
  border-radius: 8px;
  background: var(--accent-blue);
  color: #fff;
  font-size: 13px;
  font-weight: 500;
  transition: opacity 0.2s;
}
.primary-btn:hover { opacity: 0.85; }

/* Rules List */
.rules-list {
  background: var(--bg-overlay);
  border-radius: 12px;
  overflow: hidden;
}

.rules-header {
  display: grid;
  grid-template-columns: 2fr 2.5fr 1fr 80px 80px;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
  color: var(--text-muted);
  letter-spacing: 0.05em;
}

.rule-row {
  display: grid;
  grid-template-columns: 2fr 2.5fr 1fr 80px 80px;
  padding: 12px 16px;
  align-items: center;
  border-bottom: 1px solid rgba(69,71,90,0.3);
  transition: background 0.15s;
}
.rule-row:last-child { border-bottom: none; }
.rule-row:hover { background: var(--bg-hover); }

.col { font-size: 13px; color: var(--text-secondary); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.col-name { font-weight: 500; color: var(--text-primary); }

.condition-badge {
  font-size: 12px;
  padding: 2px 8px;
  border-radius: 4px;
  background: rgba(137,180,250,0.1);
  color: var(--accent-blue);
}

.container-tag {
  font-size: 11px;
  margin-left: 6px;
  padding: 1px 6px;
  border-radius: 3px;
  background: rgba(203,166,247,0.1);
  color: var(--accent-purple);
}

/* Toggle Switch */
.toggle-switch {
  width: 36px;
  height: 20px;
  border-radius: 10px;
  background: var(--bg-hover);
  position: relative;
  cursor: pointer;
  transition: background 0.2s;
}
.toggle-switch.on { background: var(--accent-green); }
.toggle-knob {
  position: absolute;
  top: 2px;
  left: 2px;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background: #fff;
  transition: transform 0.2s;
}
.toggle-switch.on .toggle-knob { transform: translateX(16px); }

.icon-btn {
  padding: 4px;
  border-radius: 4px;
  color: var(--text-muted);
  transition: all 0.15s;
  display: inline-flex;
  align-items: center;
}
.icon-btn:hover { color: var(--text-primary); background: var(--bg-hover); }
.icon-btn.danger:hover { color: var(--accent-red); background: rgba(243,139,168,0.1); }

.col-actions { display: flex; gap: 4px; }

/* History */
.history-list {
  background: var(--bg-overlay);
  border-radius: 12px;
  overflow: hidden;
}

.history-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  border-bottom: 1px solid rgba(69,71,90,0.3);
  transition: background 0.15s;
}
.history-row:last-child { border-bottom: none; }
.history-row:hover { background: var(--bg-hover); }

.dot { width: 8px; height: 8px; border-radius: 50%; display: inline-block; }
.dot.firing { background: var(--accent-red); box-shadow: 0 0 6px rgba(243,139,168,0.4); }
.dot.resolved { background: var(--accent-green); }

.history-name { font-size: 13px; font-weight: 500; color: var(--text-primary); flex: 1; }
.history-value { font-size: 12px; color: var(--text-secondary); min-width: 60px; }
.history-time { font-size: 12px; color: var(--text-muted); min-width: 140px; }
.history-badge { font-size: 11px; padding: 2px 8px; border-radius: 4px; }
.history-badge.firing { color: var(--accent-red); background: rgba(243,139,168,0.1); }
.history-badge.resolved { color: var(--accent-green); background: rgba(166,227,161,0.1); }

.empty-state { text-align: center; padding: 32px; color: var(--text-muted); font-size: 13px; }

/* Modal */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0,0,0,0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal {
  background: var(--bg-surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  width: 480px;
  max-width: 90vw;
  max-height: 85vh;
  overflow-y: auto;
  box-shadow: 0 20px 60px rgba(0,0,0,0.3);
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 18px 20px;
  border-bottom: 1px solid var(--border);
}
.modal-header h3 { font-size: 15px; font-weight: 600; color: var(--text-primary); }
.close-btn { color: var(--text-muted); padding: 4px; border-radius: 4px; display: flex; }
.close-btn:hover { color: var(--text-primary); background: var(--bg-hover); }

.modal-body { padding: 20px; display: flex; flex-direction: column; gap: 16px; }

.form-group { display: flex; flex-direction: column; gap: 6px; }
.form-group label { font-size: 12px; font-weight: 500; color: var(--text-secondary); }

.form-input {
  padding: 8px 12px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--bg-overlay);
  color: var(--text-primary);
  font-size: 13px;
  transition: border-color 0.2s;
}
.form-input:focus { border-color: var(--accent-blue); }

.form-select {
  padding: 8px 12px;
  border: 1px solid var(--border);
  border-radius: 8px;
  background: var(--bg-overlay);
  color: var(--text-primary);
  font-size: 13px;
  cursor: pointer;
}
.form-select option { background: var(--bg-overlay); color: var(--text-primary); }

.form-row { display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 12px; }

.checkbox-group { flex-direction: row; }
.checkbox-label {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  color: var(--text-primary);
  cursor: pointer;
}
.checkbox-label input[type="checkbox"] {
  width: 16px;
  height: 16px;
  accent-color: var(--accent-blue);
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  padding: 16px 20px;
  border-top: 1px solid var(--border);
}

.cancel-btn {
  padding: 8px 16px;
  border-radius: 8px;
  font-size: 13px;
  color: var(--text-secondary);
  background: var(--bg-overlay);
  transition: all 0.15s;
}
.cancel-btn:hover { background: var(--bg-hover); color: var(--text-primary); }

.save-btn {
  padding: 8px 16px;
  border-radius: 8px;
  font-size: 13px;
  font-weight: 500;
  background: var(--accent-blue);
  color: #fff;
  transition: opacity 0.2s;
}
.save-btn:hover { opacity: 0.85; }

@media (max-width: 768px) {
  .rules-header, .rule-row {
    grid-template-columns: 1.5fr 2fr 80px;
  }
  .col-duration, .col-actions { display: none; }
  .form-row { grid-template-columns: 1fr; }
}
</style>

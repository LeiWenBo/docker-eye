<template>
  <div class="logs-page">
    <!-- Toolbar -->
    <div class="logs-toolbar">
      <div class="toolbar-left">
        <div class="select-box">
          <svg class="select-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="14" height="14">
            <path d="M21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16z"/>
          </svg>
          <select v-model="selectedContainer" class="container-select">
            <option value="">选择容器...</option>
            <option v-for="c in store.containers" :key="c.id" :value="c.id">
              {{ c.name }}
            </option>
          </select>
        </div>
        <div class="search-box">
          <svg class="search-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="14" height="14">
            <circle cx="11" cy="11" r="8"/>
            <line x1="21" y1="21" x2="16.65" y2="16.65"/>
          </svg>
          <input
            v-model="filterQuery"
            type="text"
            placeholder="过滤日志..."
            class="filter-input"
          />
        </div>
      </div>
      <div class="toolbar-right">
        <button class="tool-btn" :class="{ active: autoScroll }" @click="autoScroll = !autoScroll" title="自动滚动">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="16" height="16">
            <path d="M12 5v14M19 12l-7 7-7-7"/>
          </svg>
        </button>
        <button class="tool-btn" @click="clearLogs" title="清除">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="16" height="16">
            <polyline points="3 6 5 6 21 6"/>
            <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/>
          </svg>
        </button>
      </div>
    </div>

    <!-- Log Output -->
    <div class="log-terminal" ref="terminalRef">
      <div class="log-content">
        <div
          v-for="(entry, idx) in filteredLogs"
          :key="idx"
          class="log-line"
          :class="getLogLevel(entry.message)"
        >
          <span class="log-timestamp">{{ formatTimestamp(entry.timestamp) }}</span>
          <span class="log-message">{{ entry.message }}</span>
        </div>
        <div v-if="filteredLogs.length === 0 && selectedContainer" class="log-empty">
          等待日志输出...
        </div>
        <div v-if="!selectedContainer" class="log-empty">
          请选择一个容器查看日志
        </div>
      </div>
    </div>

    <!-- Status bar -->
    <div class="status-bar">
      <span class="status-info">{{ logs.length }} 条日志</span>
      <span v-if="connected" class="status-connected">
        <span class="pulse-dot"></span> 实时连接中
      </span>
      <span v-else-if="selectedContainer" class="status-disconnected">未连接</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import { useContainerStore } from '../stores/containers'

interface LogEntry {
  message: string
  timestamp: string
  stream: string
}

const store = useContainerStore()
const route = useRoute()
const selectedContainer = ref('')
const filterQuery = ref('')
const autoScroll = ref(true)
const terminalRef = ref<HTMLElement | null>(null)
const logs = ref<LogEntry[]>([])
const connected = ref(false)
const MAX_LOGS = 1000

let logEventSource: EventSource | null = null

const filteredLogs = computed(() => {
  const q = filterQuery.value.toLowerCase()
  if (!q) return logs.value
  return logs.value.filter(l => l.message.toLowerCase().includes(q))
})

function getLogLevel(message: string): string {
  const upper = message.toUpperCase()
  if (upper.includes('ERROR') || upper.includes('ERR')) return 'level-error'
  if (upper.includes('WARN') || upper.includes('WARNING')) return 'level-warn'
  if (upper.includes('INFO')) return 'level-info'
  if (upper.includes('DEBUG')) return 'level-debug'
  return ''
}

function formatTimestamp(ts: string): string {
  if (!ts) return ''
  try {
    const d = new Date(ts)
    return d.toLocaleTimeString('zh-CN', { hour12: false }) + '.' + String(d.getMilliseconds()).padStart(3, '0')
  } catch {
    return ts
  }
}

function scrollToBottom() {
  if (autoScroll.value && terminalRef.value) {
    nextTick(() => {
      if (terminalRef.value) {
        terminalRef.value.scrollTop = terminalRef.value.scrollHeight
      }
    })
  }
}

function clearLogs() {
  logs.value = []
}

async function fetchInitialLogs(containerId: string) {
  try {
    const res = await fetch(`/api/logs/${containerId}?tail=100`)
    if (res.ok) {
      const data = await res.json()
      if (data.logs) {
        logs.value = data.logs.map((msg: string) => ({
          message: msg,
          timestamp: new Date().toISOString(),
          stream: 'stdout'
        }))
        scrollToBottom()
      }
    }
  } catch (e) {
    console.error('Failed to fetch logs:', e)
  }
}

function connectLogStream(containerId: string) {
  disconnectLogStream()

  logEventSource = new EventSource(`/api/logs/${containerId}/stream`)
  connected.value = true

  logEventSource.onmessage = (event) => {
    try {
      const data: LogEntry = JSON.parse(event.data)
      logs.value.push(data)

      // Trim to MAX_LOGS
      if (logs.value.length > MAX_LOGS) {
        logs.value = logs.value.slice(-MAX_LOGS)
      }

      scrollToBottom()
    } catch (e) {
      // Plain text fallback
      logs.value.push({
        message: event.data,
        timestamp: new Date().toISOString(),
        stream: 'stdout'
      })
      if (logs.value.length > MAX_LOGS) {
        logs.value = logs.value.slice(-MAX_LOGS)
      }
      scrollToBottom()
    }
  }

  logEventSource.onerror = () => {
    connected.value = false
  }
}

function disconnectLogStream() {
  if (logEventSource) {
    logEventSource.close()
    logEventSource = null
    connected.value = false
  }
}

watch(selectedContainer, (newId) => {
  logs.value = []
  if (newId) {
    fetchInitialLogs(newId)
    connectLogStream(newId)
  } else {
    disconnectLogStream()
  }
})

// Handle scroll to detect manual scroll (pause autoScroll)
function handleScroll() {
  if (!terminalRef.value) return
  const el = terminalRef.value
  const atBottom = el.scrollHeight - el.scrollTop - el.clientHeight < 50
  if (!atBottom && autoScroll.value) {
    autoScroll.value = false
  }
}

onMounted(async () => {
  await store.fetchContainers()

  // Check route query for preselected container
  const queryContainer = route.query.container as string
  if (queryContainer) {
    selectedContainer.value = queryContainer
  }
})

onUnmounted(() => {
  disconnectLogStream()
})
</script>

<style scoped>
.logs-page {
  padding: 24px;
  height: 100%;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.logs-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-shrink: 0;
}

.toolbar-left {
  display: flex;
  gap: 10px;
  flex: 1;
}

.toolbar-right {
  display: flex;
  gap: 6px;
}

.select-box {
  display: flex;
  align-items: center;
  gap: 8px;
  background: var(--bg-overlay);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 8px 12px;
  min-width: 180px;
}

.select-icon {
  color: var(--text-muted);
  flex-shrink: 0;
}

.container-select {
  flex: 1;
  color: var(--text-primary);
  font-size: 13px;
  background: transparent;
  cursor: pointer;
}

.container-select option {
  background: var(--bg-overlay);
  color: var(--text-primary);
}

.search-box {
  display: flex;
  align-items: center;
  gap: 8px;
  background: var(--bg-overlay);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 8px 12px;
  flex: 1;
  max-width: 280px;
  transition: border-color 0.2s;
}

.search-box:focus-within {
  border-color: var(--accent-blue);
}

.search-icon {
  color: var(--text-muted);
  flex-shrink: 0;
}

.filter-input {
  flex: 1;
  color: var(--text-primary);
  font-size: 13px;
}

.filter-input::placeholder {
  color: var(--text-muted);
}

.tool-btn {
  padding: 8px;
  border-radius: 6px;
  color: var(--text-muted);
  transition: all 0.15s;
  display: flex;
  align-items: center;
}

.tool-btn:hover {
  color: var(--text-primary);
  background: var(--bg-overlay);
}

.tool-btn.active {
  color: var(--accent-blue);
  background: rgba(137,180,250,0.1);
}

/* Terminal */
.log-terminal {
  flex: 1;
  background: var(--bg-surface);
  border: 1px solid var(--border);
  border-radius: 10px;
  overflow-y: auto;
  min-height: 0;
}

.log-content {
  padding: 12px 16px;
}

.log-line {
  display: flex;
  gap: 12px;
  padding: 2px 0;
  font-family: 'JetBrains Mono', 'Fira Code', 'Cascadia Code', monospace;
  font-size: 12px;
  line-height: 1.7;
}

.log-line:hover {
  background: rgba(69,71,90,0.3);
  border-radius: 3px;
}

.log-timestamp {
  color: var(--text-muted);
  flex-shrink: 0;
  user-select: none;
}

.log-message {
  color: var(--text-secondary);
  white-space: pre-wrap;
  word-break: break-all;
}

.log-line.level-error .log-message { color: var(--accent-red); }
.log-line.level-warn .log-message { color: var(--accent-yellow); }
.log-line.level-info .log-message { color: var(--accent-blue); }
.log-line.level-debug .log-message { color: var(--text-muted); }

.log-empty {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 200px;
  color: var(--text-muted);
  font-size: 13px;
}

/* Status Bar */
.status-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 6px 12px;
  font-size: 11px;
  color: var(--text-muted);
  flex-shrink: 0;
}

.status-connected {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--accent-green);
}

.pulse-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--accent-green);
  animation: pulse 2s infinite;
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.4; }
}

.status-disconnected {
  color: var(--text-muted);
}

.status-info {
  color: var(--text-muted);
}
</style>

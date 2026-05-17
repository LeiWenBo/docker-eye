<template>
  <div class="container-detail">
    <!-- Header -->
    <div class="detail-header">
      <div class="header-left">
        <button class="back-btn" @click="$router.push('/containers')">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="18" height="18">
            <path d="M19 12H5M12 19l-7-7 7-7"/>
          </svg>
        </button>
        <h1 class="container-title">{{ container?.name || '...' }}</h1>
        <span class="state-indicator" :class="container?.state">
          <span class="state-dot"></span>
          {{ container?.state === 'running' ? '运行中' : container?.state === 'exited' ? '已停止' : container?.state || '' }}
        </span>
      </div>
      <div class="header-actions">
        <button
          v-if="container?.state !== 'running'"
          class="action-btn start"
          @click="doAction('start')"
        >
          <svg viewBox="0 0 24 24" fill="currentColor" width="14" height="14"><polygon points="5 3 19 12 5 21 5 3"/></svg>
          启动
        </button>
        <button
          v-if="container?.state === 'running'"
          class="action-btn stop"
          @click="doAction('stop')"
        >
          <svg viewBox="0 0 24 24" fill="currentColor" width="14" height="14"><rect x="6" y="4" width="4" height="16"/><rect x="14" y="4" width="4" height="16"/></svg>
          停止
        </button>
        <button class="action-btn restart" @click="doAction('restart')">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="14" height="14"><polyline points="23 4 23 10 17 10"/><path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"/></svg>
          重启
        </button>
      </div>
    </div>

    <!-- Tabs -->
    <div class="tab-bar">
      <button :class="{ active: activeTab === 'metrics' }" @click="activeTab = 'metrics'">监控</button>
      <button :class="{ active: activeTab === 'info' }" @click="activeTab = 'info'">信息</button>
      <button :class="{ active: activeTab === 'logs' }" @click="activeTab = 'logs'">日志</button>
    </div>

    <!-- Tab Content -->
    <div class="tab-content">
      <!-- Metrics Tab -->
      <div v-if="activeTab === 'metrics'" class="metrics-tab">
        <div class="time-range-selector">
          <button :class="{active: timeRange === 'realtime'}" @click="setRange('realtime')">实时</button>
          <button :class="{active: timeRange === '1h'}" @click="setRange('1h')">1小时</button>
          <button :class="{active: timeRange === '12h'}" @click="setRange('12h')">12小时</button>
          <button :class="{active: timeRange === '24h'}" @click="setRange('24h')">24小时</button>
          <button :class="{active: timeRange === '7d'}" @click="setRange('7d')">一周</button>
          <button :class="{active: timeRange === '30d'}" @click="setRange('30d')">30天</button>
        </div>
        <div class="chart-card">
          <div class="chart-header"><span class="chart-title">CPU 使用率</span></div>
          <div ref="cpuChartRef" class="chart-area"></div>
        </div>
        <div class="chart-card">
          <div class="chart-header"><span class="chart-title">内存使用</span></div>
          <div ref="memChartRef" class="chart-area"></div>
        </div>
        <div class="chart-card">
          <div class="chart-header"><span class="chart-title">网络 I/O</span></div>
          <div ref="netChartRef" class="chart-area"></div>
        </div>
      </div>

      <!-- Info Tab -->
      <div v-if="activeTab === 'info'" class="info-tab">
        <div class="info-grid">
          <div class="info-item">
            <span class="info-label">容器 ID</span>
            <span class="info-value mono">{{ container?.id || '-' }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">镜像</span>
            <span class="info-value">{{ container?.image || '-' }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">创建时间</span>
            <span class="info-value">{{ container?.created ? new Date(container.created).toLocaleString('zh-CN') : '-' }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">运行状态</span>
            <span class="info-value">
              <span class="state-badge" :class="container?.state">{{ container?.state || '-' }}</span>
            </span>
          </div>
          <div class="info-item">
            <span class="info-label">Status</span>
            <span class="info-value">{{ container?.status || '-' }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">CPU</span>
            <span class="info-value">{{ container ? container.cpu.toFixed(1) + '%' : '-' }}</span>
          </div>
          <div class="info-item">
            <span class="info-label">内存</span>
            <span class="info-value">{{ container ? formatBytes(container.memory) : '-' }}</span>
          </div>
        </div>
      </div>

      <!-- Logs Tab -->
      <div v-if="activeTab === 'logs'" class="logs-tab">
        <div class="logs-toolbar">
          <div class="search-box">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="14" height="14"><circle cx="11" cy="11" r="8"/><line x1="21" y1="21" x2="16.65" y2="16.65"/></svg>
            <input v-model="logFilter" type="text" placeholder="过滤日志..." class="filter-input" />
          </div>
          <div class="toolbar-right">
            <button class="tool-btn" :class="{ active: autoScroll }" @click="autoScroll = !autoScroll" title="自动滚动">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="16" height="16"><path d="M12 5v14M19 12l-7 7-7-7"/></svg>
            </button>
            <button class="tool-btn" @click="logs = []" title="清除">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="16" height="16"><polyline points="3 6 5 6 21 6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg>
            </button>
          </div>
        </div>
        <div class="log-terminal" ref="terminalRef">
          <div class="log-content">
            <div v-for="(entry, idx) in filteredLogs" :key="idx" class="log-line" :class="getLogLevel(entry.message)">
              <span class="log-timestamp">{{ formatTimestamp(entry.timestamp) }}</span>
              <span class="log-message">{{ entry.message }}</span>
            </div>
            <div v-if="filteredLogs.length === 0" class="log-empty">等待日志输出...</div>
          </div>
        </div>
        <div class="status-bar">
          <span>{{ logs.length }} 条日志</span>
          <span v-if="logConnected" class="status-connected"><span class="pulse-dot"></span> 实时连接中</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import * as echarts from 'echarts'
import { useContainerStore } from '../stores/containers'

const route = useRoute()
const router = useRouter()
const store = useContainerStore()

const containerId = computed(() => route.params.id as string)
const container = computed(() => store.containers.find(c => c.id === containerId.value))

const activeTab = ref<'metrics' | 'info' | 'logs'>('metrics')

// Metrics
type TimeRange = 'realtime' | '1h' | '12h' | '24h' | '7d' | '30d'
const timeRange = ref<TimeRange>('realtime')

const cpuChartRef = ref<HTMLElement | null>(null)
const memChartRef = ref<HTMLElement | null>(null)
const netChartRef = ref<HTMLElement | null>(null)

let cpuChart: echarts.ECharts | null = null
let memChart: echarts.ECharts | null = null
let netChart: echarts.ECharts | null = null

const realtimeCpu = ref<number[]>([])
const realtimeMem = ref<number[]>([])
const realtimeNetRx = ref<number[]>([])
const realtimeNetTx = ref<number[]>([])
const realtimeLabels = ref<string[]>([])

const historyLabels = ref<string[]>([])
const historyCpu = ref<number[]>([])
const historyMem = ref<number[]>([])
const historyNetRx = ref<number[]>([])
const historyNetTx = ref<number[]>([])

let metricsEventSource: EventSource | null = null

// Logs
interface LogEntry { message: string; timestamp: string; stream: string }
const logs = ref<LogEntry[]>([])
const logFilter = ref('')
const autoScroll = ref(true)
const logConnected = ref(false)
const terminalRef = ref<HTMLElement | null>(null)
let logEventSource: EventSource | null = null

const filteredLogs = computed(() => {
  const q = logFilter.value.toLowerCase()
  if (!q) return logs.value
  return logs.value.filter(l => l.message.toLowerCase().includes(q))
})

function formatBytes(bytes: number): string {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}

function formatTimestamp(ts: string): string {
  if (!ts) return ''
  try {
    const d = new Date(ts)
    return d.toLocaleTimeString('zh-CN', { hour12: false }) + '.' + String(d.getMilliseconds()).padStart(3, '0')
  } catch { return ts }
}

function getLogLevel(message: string): string {
  const upper = message.toUpperCase()
  if (upper.includes('ERROR') || upper.includes('ERR')) return 'level-error'
  if (upper.includes('WARN') || upper.includes('WARNING')) return 'level-warn'
  if (upper.includes('INFO')) return 'level-info'
  if (upper.includes('DEBUG')) return 'level-debug'
  return ''
}

function scrollToBottom() {
  if (autoScroll.value && terminalRef.value) {
    nextTick(() => { if (terminalRef.value) terminalRef.value.scrollTop = terminalRef.value.scrollHeight })
  }
}

function getThemeColors() {
  const style = getComputedStyle(document.documentElement)
  return {
    gridColor: style.getPropertyValue('--chart-grid').trim() || '#313244',
    textColor: style.getPropertyValue('--chart-text').trim() || '#6c7086',
    tooltipBg: style.getPropertyValue('--tooltip-bg').trim() || '#313244',
    tooltipBorder: style.getPropertyValue('--tooltip-border').trim() || '#45475a',
    tooltipText: style.getPropertyValue('--tooltip-text').trim() || '#cdd6f4'
  }
}

// Chart init
function initCharts() {
  if (cpuChartRef.value) cpuChart = echarts.init(cpuChartRef.value)
  if (memChartRef.value) memChart = echarts.init(memChartRef.value)
  if (netChartRef.value) netChart = echarts.init(netChartRef.value)
  updateCharts()
}

function updateCharts() {
  const tc = getThemeColors()
  const isHistory = timeRange.value !== 'realtime'
  const labels = isHistory ? historyLabels.value : realtimeLabels.value
  const cpuData = isHistory ? historyCpu.value : realtimeCpu.value
  const memData = isHistory ? historyMem.value : realtimeMem.value
  const rxData = isHistory ? historyNetRx.value : realtimeNetRx.value
  const txData = isHistory ? historyNetTx.value : realtimeNetTx.value

  if (cpuChart) {
    cpuChart.setOption({
      tooltip: { trigger: 'axis', backgroundColor: tc.tooltipBg, borderColor: tc.tooltipBorder, textStyle: { color: tc.tooltipText, fontSize: 12 } },
      grid: { top: 10, right: 10, bottom: 24, left: 45 },
      xAxis: { type: 'category', boundaryGap: false, data: labels, axisLine: { show: false }, axisTick: { show: false }, axisLabel: { show: isHistory, color: tc.textColor, fontSize: 10 } },
      yAxis: { type: 'value', axisLine: { show: false }, axisTick: { show: false }, splitLine: { lineStyle: { color: tc.gridColor, type: 'dashed' } }, axisLabel: { color: tc.textColor, fontSize: 11, formatter: '{value}%' } },
      series: [{ type: 'line', smooth: true, symbol: 'none', lineStyle: { color: '#89b4fa', width: 2 }, itemStyle: { color: '#89b4fa' }, areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [{ offset: 0, color: 'rgba(137,180,250,0.3)' }, { offset: 1, color: 'transparent' }]) }, data: cpuData }]
    })
  }

  if (memChart) {
    memChart.setOption({
      tooltip: { trigger: 'axis', backgroundColor: tc.tooltipBg, borderColor: tc.tooltipBorder, textStyle: { color: tc.tooltipText, fontSize: 12 }, formatter: (params: any) => { const v = params[0]?.value || 0; return v >= 1024 ? (v/1024).toFixed(2)+' GB' : v.toFixed(1)+' MB' } },
      grid: { top: 10, right: 10, bottom: 24, left: 50 },
      xAxis: { type: 'category', boundaryGap: false, data: labels, axisLine: { show: false }, axisTick: { show: false }, axisLabel: { show: isHistory, color: tc.textColor, fontSize: 10 } },
      yAxis: { type: 'value', axisLine: { show: false }, axisTick: { show: false }, splitLine: { lineStyle: { color: tc.gridColor, type: 'dashed' } }, axisLabel: { color: tc.textColor, fontSize: 11, formatter: '{value} MB' } },
      series: [{ type: 'line', smooth: true, symbol: 'none', lineStyle: { color: '#a6e3a1', width: 2 }, itemStyle: { color: '#a6e3a1' }, areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [{ offset: 0, color: 'rgba(166,227,161,0.3)' }, { offset: 1, color: 'transparent' }]) }, data: memData }]
    })
  }

  if (netChart) {
    netChart.setOption({
      tooltip: { trigger: 'axis', backgroundColor: tc.tooltipBg, borderColor: tc.tooltipBorder, textStyle: { color: tc.tooltipText, fontSize: 12 } },
      legend: { data: ['Rx', 'Tx'], textStyle: { color: tc.textColor, fontSize: 11 }, bottom: 0 },
      grid: { top: 10, right: 10, bottom: 30, left: 50 },
      xAxis: { type: 'category', boundaryGap: false, data: labels, axisLine: { show: false }, axisTick: { show: false }, axisLabel: { show: isHistory, color: tc.textColor, fontSize: 10 } },
      yAxis: { type: 'value', axisLine: { show: false }, axisTick: { show: false }, splitLine: { lineStyle: { color: tc.gridColor, type: 'dashed' } }, axisLabel: { color: tc.textColor, fontSize: 11 } },
      series: [
        { name: 'Rx', type: 'line', smooth: true, symbol: 'none', lineStyle: { color: '#89b4fa', width: 2 }, itemStyle: { color: '#89b4fa' }, data: rxData },
        { name: 'Tx', type: 'line', smooth: true, symbol: 'none', lineStyle: { color: '#f9e2af', width: 2 }, itemStyle: { color: '#f9e2af' }, data: txData }
      ]
    })
  }
}

function connectMetricsStream() {
  disconnectMetricsStream()
  metricsEventSource = new EventSource('/api/stats/stream')
  metricsEventSource.onmessage = (event) => {
    try {
      const data = JSON.parse(event.data)
      const c = data.containers?.find((x: any) => x.id === containerId.value)
      if (c) {
        const now = new Date()
        const label = `${now.getMinutes()}:${String(now.getSeconds()).padStart(2, '0')}`
        realtimeCpu.value.push(c.cpu)
        realtimeMem.value.push(+(c.memory / 1024 / 1024).toFixed(2))
        realtimeNetRx.value.push(c.networkRx || 0)
        realtimeNetTx.value.push(c.networkTx || 0)
        realtimeLabels.value.push(label)
        if (realtimeCpu.value.length > 60) {
          realtimeCpu.value.shift()
          realtimeMem.value.shift()
          realtimeNetRx.value.shift()
          realtimeNetTx.value.shift()
          realtimeLabels.value.shift()
        }
        updateCharts()
      }
    } catch (e) { /* ignore */ }
  }
}

function disconnectMetricsStream() {
  if (metricsEventSource) { metricsEventSource.close(); metricsEventSource = null }
}

async function fetchHistoryMetrics(range: string) {
  try {
    const res = await fetch(`/api/metrics/container/${containerId.value}?range=${range}`)
    if (res.ok) {
      const data = await res.json()
      historyLabels.value = (data.timestamps || []).map((t: string) => {
        const d = new Date(t)
        return `${d.getHours()}:${String(d.getMinutes()).padStart(2, '0')}`
      })
      historyCpu.value = data.cpu || []
      historyMem.value = (data.memory || []).map((v: number) => +(v / 1024 / 1024).toFixed(2))
      historyNetRx.value = data.networkRx || []
      historyNetTx.value = data.networkTx || []
    }
  } catch (e) { console.error('Failed to fetch history:', e) }
  updateCharts()
}

async function setRange(range: TimeRange) {
  timeRange.value = range
  if (range === 'realtime') {
    connectMetricsStream()
    updateCharts()
  } else {
    disconnectMetricsStream()
    await fetchHistoryMetrics(range)
  }
}

// Logs
function connectLogStream() {
  disconnectLogStream()
  logEventSource = new EventSource(`/api/logs/${containerId.value}/stream`)
  logConnected.value = true
  logEventSource.onmessage = (event) => {
    try {
      const data: LogEntry = JSON.parse(event.data)
      logs.value.push(data)
    } catch {
      logs.value.push({ message: event.data, timestamp: new Date().toISOString(), stream: 'stdout' })
    }
    if (logs.value.length > 1000) logs.value = logs.value.slice(-1000)
    scrollToBottom()
  }
  logEventSource.onerror = () => { logConnected.value = false }
}

function disconnectLogStream() {
  if (logEventSource) { logEventSource.close(); logEventSource = null; logConnected.value = false }
}

async function fetchInitialLogs() {
  try {
    const res = await fetch(`/api/logs/${containerId.value}?tail=100`)
    if (res.ok) {
      const data = await res.json()
      if (data.logs) {
        logs.value = data.logs.map((msg: string) => ({ message: msg, timestamp: new Date().toISOString(), stream: 'stdout' }))
        scrollToBottom()
      }
    }
  } catch (e) { /* ignore */ }
}

async function doAction(action: 'start' | 'stop' | 'restart') {
  await store.containerAction(containerId.value, action)
  await store.fetchContainers()
}

function handleResize() {
  cpuChart?.resize()
  memChart?.resize()
  netChart?.resize()
}

// Watch tab changes
watch(activeTab, (tab) => {
  if (tab === 'metrics') {
    nextTick(() => { initCharts(); if (timeRange.value === 'realtime') connectMetricsStream() })
  } else if (tab === 'logs') {
    fetchInitialLogs()
    connectLogStream()
  }
})

onMounted(async () => {
  await store.fetchContainers()
  initCharts()
  connectMetricsStream()
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  disconnectMetricsStream()
  disconnectLogStream()
  cpuChart?.dispose()
  memChart?.dispose()
  netChart?.dispose()
  window.removeEventListener('resize', handleResize)
})
</script>

<style scoped>
.container-detail {
  padding: 24px;
  display: flex;
  flex-direction: column;
  gap: 16px;
  height: 100%;
}

.detail-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.back-btn {
  padding: 6px;
  border-radius: 6px;
  color: var(--text-muted);
  transition: all 0.15s;
  display: flex;
  align-items: center;
}
.back-btn:hover { color: var(--text-primary); background: var(--bg-overlay); }

.container-title {
  font-size: 20px;
  font-weight: 600;
  color: var(--text-primary);
}

.state-indicator {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  padding: 4px 10px;
  border-radius: 6px;
}
.state-indicator.running { color: var(--accent-green); background: rgba(166,227,161,0.1); }
.state-indicator.exited { color: var(--accent-red); background: rgba(243,139,168,0.1); }
.state-indicator.paused { color: var(--accent-yellow); background: rgba(249,226,175,0.1); }

.state-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: currentColor;
}

.header-actions {
  display: flex;
  gap: 8px;
}

.action-btn {
  padding: 6px 12px;
  border-radius: 6px;
  font-size: 12px;
  display: flex;
  align-items: center;
  gap: 4px;
  transition: all 0.15s;
}
.action-btn.start { color: var(--accent-green); }
.action-btn.start:hover { background: rgba(166,227,161,0.15); }
.action-btn.stop { color: var(--accent-red); }
.action-btn.stop:hover { background: rgba(243,139,168,0.15); }
.action-btn.restart { color: var(--accent-peach); }
.action-btn.restart:hover { background: rgba(250,179,135,0.15); }

/* Tabs */
.tab-bar {
  display: flex;
  gap: 4px;
  padding: 4px;
  background: var(--bg-overlay);
  border-radius: 8px;
  width: fit-content;
}
.tab-bar button {
  padding: 6px 16px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--text-secondary);
  cursor: pointer;
  font-size: 13px;
  transition: all 0.2s;
}
.tab-bar button:hover { color: var(--text-primary); background: var(--bg-hover); }
.tab-bar button.active { background: var(--accent-blue); color: #fff; }

.tab-content {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
}

/* Metrics Tab */
.metrics-tab {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.time-range-selector {
  display: flex;
  gap: 4px;
  padding: 4px;
  background: var(--bg-overlay);
  border-radius: 8px;
  width: fit-content;
}
.time-range-selector button {
  padding: 6px 12px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--text-secondary);
  cursor: pointer;
  font-size: 13px;
  transition: all 0.2s;
}
.time-range-selector button:hover { color: var(--text-primary); background: var(--bg-hover); }
.time-range-selector button.active { background: var(--accent-blue); color: #fff; }

.chart-card {
  background: var(--bg-overlay);
  border-radius: 12px;
  padding: 16px;
}
.chart-header { margin-bottom: 8px; }
.chart-title { font-size: 13px; font-weight: 500; color: var(--text-secondary); }
.chart-area { height: 180px; }

/* Info Tab */
.info-tab { padding: 8px 0; }
.info-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(300px, 1fr)); gap: 16px; }
.info-item { background: var(--bg-overlay); border-radius: 10px; padding: 14px 18px; display: flex; flex-direction: column; gap: 4px; }
.info-label { font-size: 11px; color: var(--text-muted); text-transform: uppercase; letter-spacing: 0.05em; }
.info-value { font-size: 14px; color: var(--text-primary); word-break: break-all; }
.info-value.mono { font-family: 'JetBrains Mono', monospace; font-size: 12px; }
.state-badge { font-size: 12px; padding: 2px 8px; border-radius: 4px; }
.state-badge.running { color: var(--accent-green); background: rgba(166,227,161,0.1); }
.state-badge.exited { color: var(--accent-red); background: rgba(243,139,168,0.1); }

/* Logs Tab */
.logs-tab { display: flex; flex-direction: column; gap: 10px; height: 100%; min-height: 400px; }
.logs-toolbar { display: flex; align-items: center; justify-content: space-between; gap: 10px; }
.search-box { display: flex; align-items: center; gap: 8px; background: var(--bg-overlay); border: 1px solid var(--border); border-radius: 8px; padding: 8px 12px; flex: 1; max-width: 300px; }
.search-box:focus-within { border-color: var(--accent-blue); }
.filter-input { flex: 1; color: var(--text-primary); font-size: 13px; background: none; border: none; outline: none; }
.filter-input::placeholder { color: var(--text-muted); }
.toolbar-right { display: flex; gap: 6px; }
.tool-btn { padding: 8px; border-radius: 6px; color: var(--text-muted); transition: all 0.15s; display: flex; align-items: center; }
.tool-btn:hover { color: var(--text-primary); background: var(--bg-overlay); }
.tool-btn.active { color: var(--accent-blue); background: rgba(137,180,250,0.1); }

.log-terminal { flex: 1; background: var(--bg-surface); border: 1px solid var(--border); border-radius: 10px; overflow-y: auto; min-height: 300px; }
.log-content { padding: 12px 16px; }
.log-line { display: flex; gap: 12px; padding: 2px 0; font-family: 'JetBrains Mono', monospace; font-size: 12px; line-height: 1.7; }
.log-line:hover { background: rgba(69,71,90,0.3); border-radius: 3px; }
.log-timestamp { color: var(--text-muted); flex-shrink: 0; user-select: none; }
.log-message { color: var(--text-secondary); white-space: pre-wrap; word-break: break-all; }
.log-line.level-error .log-message { color: var(--accent-red); }
.log-line.level-warn .log-message { color: var(--accent-yellow); }
.log-line.level-info .log-message { color: var(--accent-blue); }
.log-line.level-debug .log-message { color: var(--text-muted); }
.log-empty { display: flex; align-items: center; justify-content: center; height: 200px; color: var(--text-muted); font-size: 13px; }

.status-bar { display: flex; align-items: center; justify-content: space-between; font-size: 11px; color: var(--text-muted); }
.status-connected { display: flex; align-items: center; gap: 6px; color: var(--accent-green); }
.pulse-dot { width: 6px; height: 6px; border-radius: 50%; background: var(--accent-green); animation: pulse 2s infinite; }
@keyframes pulse { 0%, 100% { opacity: 1; } 50% { opacity: 0.4; } }
</style>

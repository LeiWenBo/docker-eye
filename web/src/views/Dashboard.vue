<template>
  <div class="dashboard">
    <!-- Container Stats Cards -->
    <div class="container-stats-cards">
      <div class="stat-card total">
        <span class="stat-card-value">{{ store.containers.length }}</span>
        <span class="stat-card-label">容器总计</span>
      </div>
      <div class="stat-card running">
        <span class="stat-card-value green">{{ store.runningCount }}</span>
        <span class="stat-card-label">运行中</span>
      </div>
      <div class="stat-card stopped">
        <span class="stat-card-value red">{{ store.containers.length - store.runningCount }}</span>
        <span class="stat-card-label">已停止</span>
      </div>
      <div class="stat-card images">
        <span class="stat-card-value blue">{{ store.imageCount }}</span>
        <span class="stat-card-label">镜像</span>
      </div>
    </div>

    <!-- Top Bar: 三段式 -->
    <div class="top-bar">
      <div class="device-info">
        <template v-if="store.systemInfo">
          <span class="status-dot"></span>
          <span class="info-item"><span class="info-icon"><svg viewBox="0 0 24 24"><rect x="2" y="3" width="20" height="14" rx="2"/><line x1="8" y1="21" x2="16" y2="21"/><line x1="12" y1="17" x2="12" y2="21"/></svg></span>{{ store.systemInfo.hostname }}</span>
          <span class="info-sep">|</span>
          <span class="info-item"><span class="info-icon"><svg viewBox="0 0 24 24"><rect x="4" y="4" width="16" height="16" rx="2"/><line x1="9" y1="9" x2="9" y2="9.01"/><line x1="15" y1="9" x2="15" y2="9.01"/><path d="M9 15h6"/></svg></span>{{ store.systemInfo.platform }} {{ store.systemInfo.platformVersion }}</span>
          <span class="info-sep">|</span>
          <span class="info-item"><span class="info-icon"><svg viewBox="0 0 24 24"><rect x="4" y="4" width="16" height="16" rx="2"/><path d="M9 9h6M9 12h6M9 15h4"/></svg></span>{{ store.systemInfo.cpuModel }} ({{ store.systemInfo.cpuCores }}C/{{ store.systemInfo.cpuThreads }}T)</span>
          <span class="info-sep">|</span>
          <span class="info-item"><span class="info-icon"><svg viewBox="0 0 24 24"><path d="M6 19V5h12v14"/><path d="M2 19h20"/><path d="M9 9h6"/><path d="M9 12h6"/></svg></span>{{ formatBytes(store.systemInfo.totalMemory) }}</span>
          <span class="info-sep">|</span>
          <span class="info-item"><span class="info-icon"><svg viewBox="0 0 24 24"><path d="M22 12H2"/><path d="M5.45 5.11L2 12v6a2 2 0 002 2h16a2 2 0 002-2v-6l-3.45-6.89A2 2 0 0016.76 4H7.24a2 2 0 00-1.79 1.11z"/><line x1="6" y1="16" x2="6.01" y2="16"/><line x1="10" y1="16" x2="10.01" y2="16"/></svg></span>{{ store.systemInfo.dockerVersion }}</span>
          <span class="info-sep">|</span>
          <span class="info-item"><span class="info-icon"><svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg></span>{{ formatUptime(store.systemInfo.uptime) }}</span>
        </template>
        <span v-else class="info-loading">加载中...</span>
      </div>
      <div class="top-bar-actions">
        <!-- Time Range Dropdown -->
        <div class="dropdown" @click.stop>
          <button class="dropdown-trigger" @click="timeDropdownOpen = !timeDropdownOpen; layoutDropdownOpen = false">
            <span class="trigger-icon"><svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/></svg></span>{{ timeRangeLabel }}<span class="dd-arrow">▾</span>
          </button>
          <div class="dropdown-menu" v-show="timeDropdownOpen">
            <button v-for="opt in timeRangeOptions" :key="opt.value"
              class="dropdown-item" :class="{ selected: timeRange === opt.value }"
              @click="selectTimeRange(opt.value as TimeRange)">{{ opt.label }}</button>
          </div>
        </div>
        <!-- Layout Dropdown -->
        <div class="dropdown" @click.stop>
          <button class="dropdown-trigger" @click="layoutDropdownOpen = !layoutDropdownOpen; timeDropdownOpen = false">
            <span class="trigger-icon"><svg viewBox="0 0 24 24"><rect x="3" y="3" width="7" height="7"/><rect x="14" y="3" width="7" height="7"/><rect x="3" y="14" width="7" height="7"/><rect x="14" y="14" width="7" height="7"/></svg></span>布局<span class="dd-arrow">▾</span>
          </button>
          <div class="dropdown-menu layout-menu" v-show="layoutDropdownOpen">
            <div class="dd-group-title">显示方式</div>
            <button class="dropdown-item" @click="displayMode = 'default'">
              <span class="radio" :class="{ on: displayMode === 'default' }"></span>默认
            </button>
            <button class="dropdown-item" @click="displayMode = 'tabs'">
              <span class="radio" :class="{ on: displayMode === 'tabs' }"></span>标签页
            </button>
            <div class="dd-divider"></div>
            <div class="dd-group-title">图表宽度</div>
            <button class="dropdown-item" @click="chartWidth = 'full'">
              <span class="radio" :class="{ on: chartWidth === 'full' }"></span>满屏
            </button>
            <button class="dropdown-item" @click="chartWidth = 'grid'">
              <span class="radio" :class="{ on: chartWidth === 'grid' }"></span>网格
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Tab Bar -->
    <div class="tab-bar" v-show="displayMode === 'tabs'">
      <button class="tab-btn" :class="{ active: activeTab === 'core' }" @click="switchTab('core')"><span class="tab-icon"><svg viewBox="0 0 24 24"><rect x="4" y="4" width="16" height="16" rx="2"/><path d="M9 9h6M9 12h6M9 15h4"/></svg></span>核心</button>
      <button class="tab-btn" :class="{ active: activeTab === 'disk' }" @click="switchTab('disk')"><span class="tab-icon"><svg viewBox="0 0 24 24"><ellipse cx="12" cy="5" rx="9" ry="3"/><path d="M21 12c0 1.66-4 3-9 3s-9-1.34-9-3"/><path d="M3 5v14c0 1.66 4 3 9 3s9-1.34 9-3V5"/></svg></span>磁盘</button>
      <button class="tab-btn" :class="{ active: activeTab === 'container' }" @click="switchTab('container')"><span class="tab-icon"><svg viewBox="0 0 24 24"><path d="M22 12H2"/><path d="M5.45 5.11L2 12v6a2 2 0 002 2h16a2 2 0 002-2v-6l-3.45-6.89A2 2 0 0016.76 4H7.24a2 2 0 00-1.79 1.11z"/><line x1="6" y1="16" x2="6.01" y2="16"/><line x1="10" y1="16" x2="10.01" y2="16"/></svg></span>容器</button>
    </div>

    <!-- Chart Grid -->
    <div class="chart-grid" :class="{ 'grid-full': chartWidth === 'full' }">
      <!-- ═══ Core ═══ -->
      <div class="chart-card" v-show="showTab('core')">
        <div class="chart-header">
          <div>
            <h3 class="chart-title">CPU 使用率</h3>
            <p class="chart-description">系统 CPU 使用百分比</p>
          </div>
          <span class="chart-value green">{{ currentCpuPercent }}%</span>
        </div>
        <div class="chart-wrapper">
          <div ref="sysCpuRef" class="chart-area"></div>
        </div>
      </div>
      <div class="chart-card" v-show="showTab('core')">
        <div class="chart-header">
          <div>
            <h3 class="chart-title">内存使用率</h3>
            <p class="chart-description">系统内存使用情况</p>
          </div>
          <span class="chart-value blue">{{ currentMemPercent }}%</span>
        </div>
        <div class="chart-wrapper">
          <div ref="sysMemRef" class="chart-area"></div>
        </div>
      </div>

      <!-- ═══ Container ═══ -->
      <div class="chart-card" v-show="showTab('container')">
        <div class="chart-header">
          <div>
            <h3 class="chart-title">CPU 使用率（按容器）</h3>
            <p class="chart-description">容器的平均 CPU 使用率</p>
          </div>
          <span class="chart-value green">{{ (store.systemStats?.cpuPercent ?? 0).toFixed(1) }}%</span>
        </div>
        <div class="chart-wrapper">
          <div ref="cpuStackRef" class="chart-area"></div>
        </div>
      </div>
      <div class="chart-card" v-show="showTab('container')">
        <div class="chart-header">
          <div>
            <h3 class="chart-title">内存使用（按容器）</h3>
            <p class="chart-description">容器的内存使用量</p>
          </div>
          <span class="chart-value blue">{{ formatBytes(store.systemStats?.memUsed ?? 0) }}</span>
        </div>
        <div class="chart-wrapper">
          <div ref="memStackRef" class="chart-area"></div>
        </div>
      </div>

      <div class="chart-card" v-show="showTab('core') && showSwap">
        <div class="chart-header">
          <div>
            <h3 class="chart-title">Swap 使用率</h3>
            <p class="chart-description">交换分区使用情况</p>
          </div>
          <span class="chart-value peach">{{ latestSwapPercent.toFixed(1) }}%</span>
        </div>
        <div class="chart-wrapper">
          <div ref="swapChartRef" class="chart-area"></div>
        </div>
      </div>

      <div class="chart-card" v-show="showTab('core')">
        <div class="chart-header">
          <div>
            <h3 class="chart-title">网络流量</h3>
            <p class="chart-description">系统网络收发速率</p>
          </div>
          <span class="chart-value-group">
            <span class="chart-mini blue">↓ {{ formatRate(latestNetRx) }}</span>
            <span class="chart-mini green">↑ {{ formatRate(latestNetTx) }}</span>
          </span>
        </div>
        <div class="chart-wrapper">
          <div ref="networkChartRef" class="chart-area"></div>
        </div>
      </div>
      <div class="chart-card" v-show="showTab('core')">
        <div class="chart-header">
          <div>
            <h3 class="chart-title">磁盘 I/O</h3>
            <p class="chart-description">磁盘读写速率</p>
          </div>
          <span class="chart-value-group">
            <span class="chart-mini teal">R {{ formatRate(latestDiskRead) }}</span>
            <span class="chart-mini peach">W {{ formatRate(latestDiskWrite) }}</span>
          </span>
        </div>
        <div class="chart-wrapper">
          <div ref="diskIOChartRef" class="chart-area"></div>
        </div>
      </div>

      <div class="chart-card" v-show="showTab('container')">
        <div class="chart-header">
          <div>
            <h3 class="chart-title">容器网络流量（按容器）</h3>
            <p class="chart-description">Docker 容器的网络流量</p>
          </div>
        </div>
        <div class="chart-wrapper">
          <div ref="containerNetRef" class="chart-area"></div>
        </div>
      </div>

      <div v-if="showTemperature" class="chart-card" v-show="showTab('core')">
        <div class="chart-header">
          <div>
            <h3 class="chart-title">温度</h3>
            <p class="chart-description">硬件温度监控</p>
          </div>
          <span class="chart-value peach">{{ store.temperature >= 0 ? store.temperature.toFixed(1) + '°C' : '--' }}</span>
        </div>
        <div class="chart-wrapper">
          <div ref="tempChartRef" class="chart-area"></div>
        </div>
      </div>
      <div v-else class="chart-card" v-show="showTab('core')">
        <div class="chart-header">
          <div>
            <h3 class="chart-title">温度</h3>
            <p class="chart-description">硬件温度监控</p>
          </div>
          <span class="chart-value peach">--</span>
        </div>
        <div class="temp-unavailable">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="32" height="32">
            <path d="M14 14.76V3.5a2.5 2.5 0 0 0-5 0v11.26a4.5 4.5 0 1 0 5 0z"/>
          </svg>
          <span>温度传感器不可用</span>
          <span class="temp-unavailable-hint">当前系统不支持温度监控</span>
        </div>
      </div>

      <!-- ═══ Disk ═══ -->
      <div class="chart-card" v-show="showTab('disk')">
        <div class="chart-header">
          <div>
            <h3 class="chart-title">磁盘使用率</h3>
            <p class="chart-description">各磁盘分区使用百分比</p>
          </div>
          <span class="chart-value blue">{{ latestDiskUsedPercent.toFixed(1) }}%</span>
        </div>
        <div class="chart-wrapper">
          <div ref="diskUsageChartRef" class="chart-area"></div>
        </div>
        <div class="disk-partitions-compact">
          <span v-for="disk in allDisks" :key="disk.mountpoint" class="disk-partition-item">
            {{ getDiskName(disk) }} {{ disk.usedPercent.toFixed(0) }}% ({{ formatBytes(disk.used) }}/{{ formatBytes(disk.total) }})
          </span>
        </div>
      </div>

      <div class="chart-card chart-card-full" v-show="showTab('core')">
        <div class="chart-header">
          <div>
            <h3 class="chart-title">系统负载</h3>
            <p class="chart-description">系统平均负载 (1/5/15分钟)</p>
          </div>
          <span class="chart-value-group">
            <span class="chart-mini blue">L1: {{ store.loadAvg.load1.toFixed(2) }}</span>
            <span class="chart-mini green">L5: {{ store.loadAvg.load5.toFixed(2) }}</span>
            <span class="chart-mini peach">L15: {{ store.loadAvg.load15.toFixed(2) }}</span>
          </span>
        </div>
        <div class="chart-wrapper">
          <div ref="loadChartRef" class="chart-area"></div>
        </div>
      </div>

      <!-- Container Table -->
      <div class="chart-card container-card" v-show="showTab('container')">
        <div class="chart-header">
          <div>
            <h3 class="chart-title">容器列表</h3>
            <p class="chart-description">所有 Docker 容器状态</p>
          </div>
        </div>
        <div class="container-table-wrapper">
          <table class="container-table">
            <thead>
              <tr>
                <th>名称</th>
                <th>CPU%</th>
                <th>内存</th>
                <th>网络</th>
                <th>健康状态</th>
                <th>端口</th>
                <th>镜像</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="container in store.containers" :key="container.id">
                <td class="cell-name">
                  <span class="state-dot" :class="container.state"></span>
                  <span class="container-name">{{ container.name }}</span>
                </td>
                <td class="cell-cpu">{{ container.cpu.toFixed(1) }}%</td>
                <td class="cell-mem">{{ formatBytes(container.memory) }}</td>
                <td class="cell-net">
                  <span class="net-rx">↓{{ formatRate(container.networkRx || 0) }}</span>
                  <span class="net-tx">↑{{ formatRate(container.networkTx || 0) }}</span>
                </td>
                <td class="cell-health">
                  <span class="health-badge" :class="container.health">{{ formatHealth(container.health) }}</span>
                </td>
                <td class="cell-ports">{{ formatPorts(container.ports) }}</td>
                <td class="cell-image" :title="container.image">{{ container.image }}</td>
              </tr>
            </tbody>
          </table>
          <div v-if="store.containers.length === 0" class="empty-state">暂无容器</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch, computed, nextTick } from 'vue'
import * as echarts from 'echarts'
import { useContainerStore } from '../stores/containers'
import { useThemeStore } from '../stores/theme'

const store = useContainerStore()
const themeStore = useThemeStore()

// Time range - no more 'realtime'
type TimeRange = '1m' | '1h' | '12h' | '24h' | '7d' | '30d'
const timeRange = ref<TimeRange>('1m')

// Layout state
const displayMode = ref<'default' | 'tabs'>('default')
const chartWidth = ref<'full' | 'grid'>('grid')
const activeTab = ref<'core' | 'disk' | 'container'>('core')

// Dropdown state
const timeDropdownOpen = ref(false)
const layoutDropdownOpen = ref(false)

// Time range options & label
const timeRangeOptions = [
  { value: '1m', label: '1 分钟' },
  { value: '1h', label: '1 小时' },
  { value: '12h', label: '12 小时' },
  { value: '24h', label: '24 小时' },
  { value: '7d', label: '一周' },
  { value: '30d', label: '30 天' },
]
const timeRangeLabel = computed(() => {
  return timeRangeOptions.find(o => o.value === timeRange.value)?.label || timeRange.value
})

function showTab(tab: string): boolean {
  return displayMode.value === 'default' || activeTab.value === tab
}

function selectTimeRange(range: TimeRange) {
  timeDropdownOpen.value = false
  setRange(range)
}

function switchTab(tab: 'core' | 'disk' | 'container') {
  activeTab.value = tab
  nextTick(() => handleResize())
}

function closeAllDropdowns() {
  timeDropdownOpen.value = false
  layoutDropdownOpen.value = false
}

// All time ranges are realtime (continuously scrolling)
function isRealtimeRange(_range?: string): boolean {
  return true
}
const historyLoading = ref(false)

// History data for chart display
const historyTimeLabels = ref<string[]>([])
const historyCpuData = ref<number[]>([])
const historyMemData = ref<number[]>([])
const historyNetRx = ref<number[]>([])
const historyNetTx = ref<number[]>([])
const historyDiskRead = ref<number[]>([])
const historyDiskWrite = ref<number[]>([])
const historyLoad1 = ref<number[]>([])
const historyLoad5 = ref<number[]>([])
const historyLoad15 = ref<number[]>([])
const historyDiskUsedPercent = ref<number[]>([])
const historyTemperature = ref<number[]>([])
const historyContainers = ref<Array<{ id: string; name: string; cpu: number[]; memory: number[]; networkRx?: number[]; networkTx?: number[] }>>([])
const historySwap = ref<number[]>([])

// Swap visibility
const showSwap = computed(() => {
  if (isRealtimeRange()) {
    return store.swapTotal > 0
  }
  return historySwap.value.length > 0 && historySwap.value.some(v => v > 0)
})

const latestSwapPercent = computed(() => {
  if (isRealtimeRange() && store.swapHistory.length > 0) {
    return store.swapHistory[store.swapHistory.length - 1].value
  }
  if (historySwap.value.length > 0) return historySwap.value[historySwap.value.length - 1]
  return 0
})
// Temperature visibility
const showTemperature = computed(() => {
  if (isRealtimeRange()) {
    return store.temperature >= 0 || store.temperatureHistory.length > 0
  }
  return historyTemperature.value.some(v => v >= 0)
})

// Show all physical disks returned by backend (already filtered server-side)
const allDisks = computed(() => store.disks)

function getDiskName(disk: { mountpoint: string; device: string }): string {
  if (disk.mountpoint === '/') return '本机'
  if (disk.mountpoint.startsWith('/Volumes/')) {
    return disk.mountpoint.replace('/Volumes/', '')
  }
  return disk.mountpoint
}

// Latest values for header display
const latestNetRx = computed(() => {
  if (isRealtimeRange() && store.networkRxHistory.length > 0) {
    return store.networkRxHistory[store.networkRxHistory.length - 1].value
  }
  if (historyNetRx.value.length > 0) return historyNetRx.value[historyNetRx.value.length - 1]
  return 0
})
const latestNetTx = computed(() => {
  if (isRealtimeRange() && store.networkTxHistory.length > 0) {
    return store.networkTxHistory[store.networkTxHistory.length - 1].value
  }
  if (historyNetTx.value.length > 0) return historyNetTx.value[historyNetTx.value.length - 1]
  return 0
})
const latestDiskRead = computed(() => {
  if (isRealtimeRange() && store.diskReadHistory.length > 0) {
    return store.diskReadHistory[store.diskReadHistory.length - 1].value
  }
  if (historyDiskRead.value.length > 0) return historyDiskRead.value[historyDiskRead.value.length - 1]
  return 0
})
const latestDiskWrite = computed(() => {
  if (isRealtimeRange() && store.diskWriteHistory.length > 0) {
    return store.diskWriteHistory[store.diskWriteHistory.length - 1].value
  }
  if (historyDiskWrite.value.length > 0) return historyDiskWrite.value[historyDiskWrite.value.length - 1]
  return 0
})
const latestDiskUsedPercent = computed(() => {
  if (isRealtimeRange() && store.diskUsedPercentHistory.length > 0) {
    return store.diskUsedPercentHistory[store.diskUsedPercentHistory.length - 1].value
  }
  if (historyDiskUsedPercent.value.length > 0) return historyDiskUsedPercent.value[historyDiskUsedPercent.value.length - 1]
  return 0
})

// Current system CPU/Memory percent for header display
const currentCpuPercent = computed(() => {
  if (isRealtimeRange() && store.cpuHistory.length > 0) {
    return store.cpuHistory[store.cpuHistory.length - 1].value.toFixed(1)
  }
  if (historyCpuData.value.length > 0) return historyCpuData.value[historyCpuData.value.length - 1].toFixed(1)
  return (store.systemStats?.cpuPercent ?? 0).toFixed(1)
})

const currentMemPercent = computed(() => {
  if (isRealtimeRange() && store.memHistory.length > 0) {
    return store.memHistory[store.memHistory.length - 1].value.toFixed(1)
  }
  if (historyMemData.value.length > 0) return historyMemData.value[historyMemData.value.length - 1].toFixed(1)
  return (store.systemStats?.memPercent ?? 0).toFixed(1)
})

async function setRange(range: TimeRange) {
  timeRange.value = range
  // Always pause SSE append before loading new data
  store.setSseAppendEnabled(false)
  // Update store's maxDurationMs based on the time window (with 1.5x buffer for SSE overlap)
  const windowDurations: Record<string, number> = {
    '1m': 60 * 1000, '1h': 3600 * 1000, '12h': 12 * 3600 * 1000,
    '24h': 24 * 3600 * 1000, '7d': 7 * 24 * 3600 * 1000, '30d': 30 * 24 * 3600 * 1000
  }
  const durationMs = windowDurations[range] || 60 * 1000
  store.setMaxHistorySize(Math.floor(durationMs / 1000 * 1.5))
  await fetchHistoryData(range)
  // All ranges are realtime - always re-enable SSE append
  store.setSseAppendEnabled(true)
}

async function fetchHistoryData(range: string) {
  historyLoading.value = true
  let rawIsoTimestamps: string[] = []
  try {
    const [sysRes, conRes] = await Promise.all([
      fetch(`/api/metrics/system?range=${range}`),
      fetch(`/api/metrics/containers?range=${range}`)
    ])
    if (sysRes.ok) {
      const sys = await sysRes.json()
      // Convert DB timestamps (UTC, "YYYY-MM-DD HH:MM:SS") to proper ISO format
      rawIsoTimestamps = (sys.timestamps || []).map((t: string) =>
        t.includes('T') ? t : t.replace(' ', 'T') + 'Z'
      )
      historyTimeLabels.value = rawIsoTimestamps.map((t: string) => {
        const d = new Date(t)
        if (range === '1m') {
          return `${d.getHours()}:${String(d.getMinutes()).padStart(2, '0')}:${String(d.getSeconds()).padStart(2, '0')}`
        } else if (range === '1h' || range === '12h') {
          return `${d.getHours()}:${String(d.getMinutes()).padStart(2, '0')}`
        } else if (range === '24h') {
          return `${d.getHours()}:${String(d.getMinutes()).padStart(2, '0')}`
        } else {
          return `${d.getMonth()+1}/${d.getDate()} ${d.getHours()}:${String(d.getMinutes()).padStart(2, '0')}`
        }
      })
      historyCpuData.value = sys.cpu || []
      historyMemData.value = sys.memory || []
      historyNetRx.value = sys.netRx || []
      historyNetTx.value = sys.netTx || []
      historyDiskRead.value = sys.diskRead || []
      historyDiskWrite.value = sys.diskWrite || []
      historyLoad1.value = sys.load1 || []
      historyLoad5.value = sys.load5 || []
      historyLoad15.value = sys.load15 || []
      historyDiskUsedPercent.value = sys.diskUsedPercent || []
      historyTemperature.value = sys.temperature || []
      historySwap.value = sys.swap || []
    }
    if (conRes.ok) {
      const con = await conRes.json()
      historyContainers.value = con.containers || []
      if (con.timestamps && con.timestamps.length > 0) {
        rawIsoTimestamps = con.timestamps.map((t: string) =>
          t.includes('T') ? t : t.replace(' ', 'T') + 'Z'
        )
        historyTimeLabels.value = rawIsoTimestamps.map((t: string) => {
          const d = new Date(t)
          if (range === '1m') {
            return `${d.getHours()}:${String(d.getMinutes()).padStart(2, '0')}:${String(d.getSeconds()).padStart(2, '0')}`
          } else if (range === '1h' || range === '12h') {
            return `${d.getHours()}:${String(d.getMinutes()).padStart(2, '0')}`
          } else if (range === '24h') {
            return `${d.getHours()}:${String(d.getMinutes()).padStart(2, '0')}`
          } else {
            return `${d.getMonth()+1}/${d.getDate()} ${d.getHours()}:${String(d.getMinutes()).padStart(2, '0')}`
          }
        })
      }
    }

    // All ranges are realtime: seed store arrays from history so SSE appends after
    {
      // Use timestamps from the already-fetched sys response (no extra API call needed)
      const timestamps = historyTimeLabels.value
      // Clip to window size to ensure chart never shows more than the selected range
      const winSize = getRealtimeWindow()
      const clippedTimestamps = timestamps.length > winSize ? timestamps.slice(-winSize) : timestamps
      const clippedIsoTs = rawIsoTimestamps.length > winSize ? rawIsoTimestamps.slice(-winSize) : rawIsoTimestamps
      const clippedCpu = historyCpuData.value.length > winSize ? historyCpuData.value.slice(-winSize) : historyCpuData.value
      const clippedMem = historyMemData.value.length > winSize ? historyMemData.value.slice(-winSize) : historyMemData.value
      const clippedNetRx = historyNetRx.value.length > winSize ? historyNetRx.value.slice(-winSize) : historyNetRx.value
      const clippedNetTx = historyNetTx.value.length > winSize ? historyNetTx.value.slice(-winSize) : historyNetTx.value
      const clippedDiskRead = historyDiskRead.value.length > winSize ? historyDiskRead.value.slice(-winSize) : historyDiskRead.value
      const clippedDiskWrite = historyDiskWrite.value.length > winSize ? historyDiskWrite.value.slice(-winSize) : historyDiskWrite.value
      const clippedDiskUsed = historyDiskUsedPercent.value.length > winSize ? historyDiskUsedPercent.value.slice(-winSize) : historyDiskUsedPercent.value
      const clippedLoad1 = historyLoad1.value.length > winSize ? historyLoad1.value.slice(-winSize) : historyLoad1.value
      const clippedLoad5 = historyLoad5.value.length > winSize ? historyLoad5.value.slice(-winSize) : historyLoad5.value
      const clippedLoad15 = historyLoad15.value.length > winSize ? historyLoad15.value.slice(-winSize) : historyLoad15.value
      const clippedTemp = historyTemperature.value.length > winSize ? historyTemperature.value.slice(-winSize) : historyTemperature.value
      const clippedSwap = historySwap.value.length > winSize ? historySwap.value.slice(-winSize) : historySwap.value

      store.timeLabels.splice(0, store.timeLabels.length, ...clippedTimestamps)
      store.cpuHistory.splice(0, store.cpuHistory.length, ...clippedCpu.map((v, i) => ({ time: clippedIsoTs[i] || '', value: v })))
      store.memHistory.splice(0, store.memHistory.length, ...clippedMem.map((v, i) => ({ time: clippedIsoTs[i] || '', value: v })))
      store.networkRxHistory.splice(0, store.networkRxHistory.length, ...clippedNetRx.map((v, i) => ({ time: clippedIsoTs[i] || '', value: v })))
      store.networkTxHistory.splice(0, store.networkTxHistory.length, ...clippedNetTx.map((v, i) => ({ time: clippedIsoTs[i] || '', value: v })))
      store.diskReadHistory.splice(0, store.diskReadHistory.length, ...clippedDiskRead.map((v, i) => ({ time: clippedIsoTs[i] || '', value: v })))
      store.diskWriteHistory.splice(0, store.diskWriteHistory.length, ...clippedDiskWrite.map((v, i) => ({ time: clippedIsoTs[i] || '', value: v })))
      store.diskUsedPercentHistory.splice(0, store.diskUsedPercentHistory.length, ...clippedDiskUsed.map((v, i) => ({ time: clippedIsoTs[i] || '', value: v })))
      store.loadAvg1History.splice(0, store.loadAvg1History.length, ...clippedLoad1.map((v, i) => ({ time: clippedIsoTs[i] || '', value: v })))
      store.loadAvg5History.splice(0, store.loadAvg5History.length, ...clippedLoad5.map((v, i) => ({ time: clippedIsoTs[i] || '', value: v })))
      store.loadAvg15History.splice(0, store.loadAvg15History.length, ...clippedLoad15.map((v, i) => ({ time: clippedIsoTs[i] || '', value: v })))
      store.temperatureHistory.splice(0, store.temperatureHistory.length, ...clippedTemp.filter(v => v >= 0).map((v, i) => ({ time: clippedIsoTs[i] || '', value: v })))
      store.swapHistory.splice(0, store.swapHistory.length, ...clippedSwap.map((v, i) => ({ time: clippedIsoTs[i] || '', value: v })))

      // CRITICAL: Also seed per-container history (CPU/Memory stacked charts use this)
      // Pad container arrays to match labels length so data aligns with X-axis
      const labelsLen = store.timeLabels.length
      store.containerHistory.clear()
      for (const c of historyContainers.value) {
        const cpuArr = c.cpu.length > winSize ? c.cpu.slice(-winSize) : c.cpu
        const memArr = c.memory.length > winSize ? c.memory.slice(-winSize) : c.memory
        const rxArr = (c.networkRx || []).length > winSize ? (c.networkRx || []).slice(-winSize) : (c.networkRx || [])
        const txArr = (c.networkTx || []).length > winSize ? (c.networkTx || []).slice(-winSize) : (c.networkTx || [])
        // Pad front with 0 if container data is shorter than labels
        const padArr = (arr: number[]) => {
          if (arr.length >= labelsLen) return arr.slice(-labelsLen)
          return [...new Array(labelsLen - arr.length).fill(0), ...arr]
        }
        store.containerHistory.set(c.id, {
          cpuHistory: padArr(cpuArr),
          memHistory: padArr(memArr),
          networkRxHistory: padArr(rxArr),
          networkTxHistory: padArr(txArr)
        })
        store.containerNames.set(c.id, c.name)
      }
    }
  } catch (e) {
    console.error('Failed to fetch history data:', e)
  } finally {
    historyLoading.value = false
    // Charts DOM is always present (no v-if), just ensure instances exist and update
    await nextTick()
    initChartsIfNeeded()
    updateAllCharts(true)
    // Bump dataVersion AFTER historyLoading=false so the watch can fire as backup
    store.dataVersion++
  }
}

const cpuStackRef = ref<HTMLElement | null>(null)
const memStackRef = ref<HTMLElement | null>(null)
const sysCpuRef = ref<HTMLElement | null>(null)
const sysMemRef = ref<HTMLElement | null>(null)
const networkChartRef = ref<HTMLElement | null>(null)
const diskIOChartRef = ref<HTMLElement | null>(null)
const diskUsageChartRef = ref<HTMLElement | null>(null)
const loadChartRef = ref<HTMLElement | null>(null)
const tempChartRef = ref<HTMLElement | null>(null)
const swapChartRef = ref<HTMLElement | null>(null)
const containerNetRef = ref<HTMLElement | null>(null)

let cpuStackChart: echarts.ECharts | null = null
let memStackChart: echarts.ECharts | null = null
let sysCpuChart: echarts.ECharts | null = null
let sysMemChart: echarts.ECharts | null = null
let networkChart: echarts.ECharts | null = null
let diskIOChart: echarts.ECharts | null = null
let diskUsageChart: echarts.ECharts | null = null
let loadChart: echarts.ECharts | null = null
let tempChart: echarts.ECharts | null = null
let swapChart: echarts.ECharts | null = null
let containerNetChart: echarts.ECharts | null = null

let diskRefreshTimer: ReturnType<typeof setInterval> | null = null

// Theme-aware colors
const DARK_COLORS = ['#89b4fa', '#a6e3a1', '#f38ba8', '#f9e2af', '#fab387', '#cba6f7', '#94e2d5', '#74c7ec', '#f5c2e7', '#b4befe']
const LIGHT_COLORS = ['#1e66f5', '#40a02b', '#d20f39', '#df8e1d', '#fe640b', '#8839ef', '#179299', '#04a5e5', '#ea76cb', '#7287fd']

function getColors() {
  return themeStore.isDark() ? DARK_COLORS : LIGHT_COLORS
}

function getAreaOpacity() {
  return themeStore.isDark() ? 0.3 : 0.1
}

// 统一计算X轴刻度间隔
function getXAxisInterval(dataLength: number): number {
  const targetTicks = chartWidth.value === 'full' ? 30 : getDefaultTicks()
  if (dataLength <= targetTicks) return 0
  return Math.floor(dataLength / targetTicks)
}

function getDefaultTicks(): number {
  switch (timeRange.value) {
    case '24h': return 20
    default: return 10
  }
}

function formatBytes(bytes: number): string {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}

function formatRate(bytesPerSec: number): string {
  if (!bytesPerSec || bytesPerSec <= 0) return '0 B/s'
  const k = 1024
  const sizes = ['B/s', 'KB/s', 'MB/s', 'GB/s']
  const i = Math.min(Math.floor(Math.log(bytesPerSec) / Math.log(k)), sizes.length - 1)
  return parseFloat((bytesPerSec / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}

function formatUptime(seconds: number): string {
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor((seconds % 86400) / 3600)
  if (days > 0) return `${days}天${hours}小时`
  return `${hours}小时`
}

function formatHealth(health: string): string {
  switch (health) {
    case 'healthy': return '健康'
    case 'unhealthy': return '异常'
    case 'starting': return '启动中'
    case 'stopped': return '已停止'
    case 'none': return '无检查'
    default: return health || '--'
  }
}

function formatPorts(ports: Array<{ privatePort: number; publicPort?: number; ip?: string; type: string }> | undefined): string {
  if (!ports || ports.length === 0) return '--'
  return ports.map(p => {
    if (p.publicPort) {
      return `${p.publicPort}→${p.privatePort}/${p.type}`
    }
    return `${p.privatePort}/${p.type}`
  }).join(', ')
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

// Get window size for realtime scrolling
function getRealtimeWindow(): number {
  switch (timeRange.value) {
    case '1m': return 120       // 120段 × 0.5秒
    case '1h': return 60        // 60段 × 1分钟
    case '12h': return 72       // 72段 × 10分钟
    case '24h': return 72       // 72段 × 20分钟
    case '7d': return 84        // 84段 × 2小时
    case '30d': return 90       // 90段 × 8小时
    default: return 120
  }
}

// Get window duration in milliseconds for time-based filtering
// Index-based windowing: use slice(-maxPoints) instead of time-based cutting.
// Reason: timeLabels stores simplified format like "8:26:30", parseTimeLabel loses
// millisecond precision causing cumulative errors → window cut fails → charts freeze.
// Since backend SSE pushes 1 point/sec, array length IS the time dimension.
function windowData<T>(data: T[], _labels?: string[]): T[] {
  const maxPoints = store.maxHistorySize
  if (data.length <= maxPoints) return data
  return data.slice(-maxPoints)
}

// Window labels by max points (same index-based approach)
function windowLabels(labels: string[]): string[] {
  const maxPoints = store.maxHistorySize
  if (labels.length <= maxPoints) return labels
  return labels.slice(-maxPoints)
}

function getChartLabels(): string[] {
  if (isRealtimeRange()) {
    return windowLabels([...store.timeLabels])
  }
  return historyTimeLabels.value
}

// Align container data array to match labels length by padding front with null
// This fixes the issue where container data has fewer points than system timestamps,
// causing ECharts to leave the right portion of the chart empty.
function alignToLabels(data: (number | null)[], labelsLength: number): (number | null)[] {
  if (data.length === labelsLength) return data
  if (data.length > labelsLength) return data.slice(-labelsLength)
  if (data.length === 0) return new Array(labelsLength).fill(null)
  const padding = new Array(labelsLength - data.length).fill(null)
  return [...padding, ...data]
}

function initChartsIfNeeded() {
  if (!sysCpuChart && sysCpuRef.value) sysCpuChart = echarts.init(sysCpuRef.value)
  if (!sysMemChart && sysMemRef.value) sysMemChart = echarts.init(sysMemRef.value)
  if (!cpuStackChart && cpuStackRef.value) cpuStackChart = echarts.init(cpuStackRef.value)
  if (!memStackChart && memStackRef.value) memStackChart = echarts.init(memStackRef.value)
  if (!networkChart && networkChartRef.value) networkChart = echarts.init(networkChartRef.value)
  if (!diskIOChart && diskIOChartRef.value) diskIOChart = echarts.init(diskIOChartRef.value)
  if (!diskUsageChart && diskUsageChartRef.value) diskUsageChart = echarts.init(diskUsageChartRef.value)
  if (!loadChart && loadChartRef.value) loadChart = echarts.init(loadChartRef.value)
  if (!tempChart && tempChartRef.value) tempChart = echarts.init(tempChartRef.value)
  if (!swapChart && swapChartRef.value) swapChart = echarts.init(swapChartRef.value)
  if (!containerNetChart && containerNetRef.value) containerNetChart = echarts.init(containerNetRef.value)
}

function updateSysCpuChart() {
  if (!sysCpuChart) return
  const tc = getThemeColors()
  const isAppend = isRealtimeRange()
  const labels = getChartLabels()
  const data = windowData(isAppend ? store.cpuHistory.map(h => h.value) : historyCpuData.value)
  const cpuColor = themeStore.isDark() ? '#a6e3a1' : '#40a02b'

  sysCpuChart.setOption({
    tooltip: {
      trigger: 'axis', axisPointer: { type: 'cross' }, backgroundColor: tc.tooltipBg, borderColor: tc.tooltipBorder,
      textStyle: { color: tc.tooltipText, fontSize: 12 },
      formatter: (params: any) => params.map((p: any) => `${p.seriesName}: ${p.value.toFixed(1)}%`).join('<br/>')
    },
    legend: { show: false },
    grid: { top: 10, right: 10, bottom: 38, left: 40 },
    xAxis: {
      type: 'category', boundaryGap: false, data: labels,
      axisLine: { show: false }, axisTick: { show: false },
      axisLabel: { color: tc.textColor, fontSize: 10, margin: 12, interval: getXAxisInterval(labels.length) }
    },
    yAxis: {
      type: 'value', min: 0, max: 100,
      axisLine: { show: false }, axisTick: { show: false },
      splitLine: { lineStyle: { color: tc.gridColor, type: 'dashed' } },
      axisLabel: { color: tc.textColor, fontSize: 11, formatter: '{value}%' }
    },
    series: [
      {
        name: 'CPU', type: 'line', smooth: true, smoothMonotone: 'x', symbol: 'none',
        lineStyle: { color: cpuColor, width: 2 }, itemStyle: { color: cpuColor },
        areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [{ offset: 0, color: cpuColor + (themeStore.isDark() ? '33' : '1a') }, { offset: 1, color: 'transparent' }]) },
        data
      }
    ]
  })
}

function updateSysMemChart() {
  if (!sysMemChart) return
  const tc = getThemeColors()
  const isAppend = isRealtimeRange()
  const labels = getChartLabels()
  const data = windowData(isAppend ? store.memHistory.map(h => h.value) : historyMemData.value)
  const memColor = themeStore.isDark() ? '#89b4fa' : '#1e66f5'

  sysMemChart.setOption({
    tooltip: {
      trigger: 'axis', axisPointer: { type: 'cross' }, backgroundColor: tc.tooltipBg, borderColor: tc.tooltipBorder,
      textStyle: { color: tc.tooltipText, fontSize: 12 },
      formatter: (params: any) => params.map((p: any) => `${p.seriesName}: ${p.value.toFixed(1)}%`).join('<br/>')
    },
    legend: { show: false },
    grid: { top: 10, right: 10, bottom: 38, left: 40 },
    xAxis: {
      type: 'category', boundaryGap: false, data: labels,
      axisLine: { show: false }, axisTick: { show: false },
      axisLabel: { color: tc.textColor, fontSize: 10, margin: 12, interval: getXAxisInterval(labels.length) }
    },
    yAxis: {
      type: 'value', min: 0, max: 100,
      axisLine: { show: false }, axisTick: { show: false },
      splitLine: { lineStyle: { color: tc.gridColor, type: 'dashed' } },
      axisLabel: { color: tc.textColor, fontSize: 11, formatter: '{value}%' }
    },
    series: [
      {
        name: '内存', type: 'line', smooth: true, smoothMonotone: 'x', symbol: 'none',
        lineStyle: { color: memColor, width: 2 }, itemStyle: { color: memColor },
        areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [{ offset: 0, color: memColor + (themeStore.isDark() ? '33' : '1a') }, { offset: 1, color: 'transparent' }]) },
        data
      }
    ]
  })
}

function updateStackedCpuChart(forceReplace = false) {
  if (!cpuStackChart) return
  const tc = getThemeColors()
  const colors = getColors()
  const areaOpacity = getAreaOpacity()
  const isAppend = isRealtimeRange()
  const labels = getChartLabels()
  const names: string[] = []
  const series: any[] = []

  if (!isAppend && historyContainers.value.length > 0) {
    historyContainers.value.forEach((c, idx) => {
      names.push(c.name)
      series.push({
        name: c.name, type: 'line', stack: 'cpu', smooth: true, smoothMonotone: 'x', symbol: 'none',
        areaStyle: { opacity: areaOpacity }, emphasis: { focus: 'series' },
        lineStyle: { width: 1.5, color: colors[idx % colors.length] },
        itemStyle: { color: colors[idx % colors.length] },
        data: alignToLabels(c.cpu, labels.length)
      })
    })
  } else {
    const entries = Array.from(store.containerHistory.entries())
    entries.forEach(([id, hist], idx) => {
      const name = store.containerNames.get(id) || id.substring(0, 8)
      names.push(name)
      series.push({
        name, type: 'line', stack: 'cpu', smooth: true, smoothMonotone: 'x', symbol: 'none',
        areaStyle: { opacity: areaOpacity }, emphasis: { focus: 'series' },
        lineStyle: { width: 1.5, color: colors[idx % colors.length] },
        itemStyle: { color: colors[idx % colors.length] },
        data: alignToLabels(windowData(hist.cpuHistory), labels.length)
      })
    })
  }

  cpuStackChart.setOption({
    color: colors,
    tooltip: {
      trigger: 'axis', axisPointer: { type: 'cross' },
      backgroundColor: tc.tooltipBg, borderColor: tc.tooltipBorder,
      textStyle: { color: tc.tooltipText, fontSize: 12 },
      formatter: (params: any) => {
        let tip = `<div style="font-size:11px;margin-bottom:4px">${params[0]?.axisValue || ''}</div>`
        for (const p of params) {
          tip += `<div style="display:flex;align-items:center;gap:6px"><span style="display:inline-block;width:8px;height:8px;border-radius:50%;background:${p.color}"></span>${p.seriesName}: ${p.value.toFixed(2)}%</div>`
        }
        return tip
      }
    },
    legend: { show: false },
    grid: { top: 10, right: 10, bottom: 38, left: 40 },
    xAxis: {
      type: 'category', boundaryGap: false, data: labels,
      axisLine: { show: false }, axisTick: { show: false },
      axisLabel: { color: tc.textColor, fontSize: 10, margin: 12, interval: getXAxisInterval(labels.length) }
    },
    yAxis: {
      type: 'value', axisLine: { show: false }, axisTick: { show: false },
      splitLine: { lineStyle: { color: tc.gridColor, type: 'dashed' } },
      axisLabel: { color: tc.textColor, fontSize: 11, formatter: '{value}%' }
    },
    series
  }, forceReplace ? { replaceMerge: ['series'] } : { notMerge: false, lazyUpdate: true })
}

function updateStackedMemChart(forceReplace = false) {
  if (!memStackChart) return
  const tc = getThemeColors()
  const colors = getColors()
  const areaOpacity = getAreaOpacity()
  const isAppend = isRealtimeRange()
  const labels = getChartLabels()
  const names: string[] = []
  const series: any[] = []

  if (!isAppend && historyContainers.value.length > 0) {
    historyContainers.value.forEach((c, idx) => {
      names.push(c.name)
      series.push({
        name: c.name, type: 'line', stack: 'mem', smooth: true, smoothMonotone: 'x', symbol: 'none',
        areaStyle: { opacity: areaOpacity }, emphasis: { focus: 'series' },
        lineStyle: { width: 1.5, color: colors[idx % colors.length] },
        itemStyle: { color: colors[idx % colors.length] },
        data: alignToLabels(c.memory.map((v: number) => +(v / 1024 / 1024).toFixed(2)), labels.length)
      })
    })
  } else {
    const entries = Array.from(store.containerHistory.entries())
    entries.forEach(([id, hist], idx) => {
      const name = store.containerNames.get(id) || id.substring(0, 8)
      names.push(name)
      series.push({
        name, type: 'line', stack: 'mem', smooth: true, smoothMonotone: 'x', symbol: 'none',
        areaStyle: { opacity: areaOpacity }, emphasis: { focus: 'series' },
        lineStyle: { width: 1.5, color: colors[idx % colors.length] },
        itemStyle: { color: colors[idx % colors.length] },
        data: alignToLabels(windowData(hist.memHistory.map((v: number) => +(v / 1024 / 1024).toFixed(2))), labels.length)
      })
    })
  }

  memStackChart.setOption({
    color: colors,
    tooltip: {
      trigger: 'axis', axisPointer: { type: 'cross' },
      backgroundColor: tc.tooltipBg, borderColor: tc.tooltipBorder,
      textStyle: { color: tc.tooltipText, fontSize: 12 },
      formatter: (params: any) => {
        let tip = `<div style="font-size:11px;margin-bottom:4px">${params[0]?.axisValue || ''}</div>`
        for (const p of params) {
          const val = p.value >= 1024 ? (p.value / 1024).toFixed(2) + ' GB' : p.value.toFixed(1) + ' MB'
          tip += `<div style="display:flex;align-items:center;gap:6px"><span style="display:inline-block;width:8px;height:8px;border-radius:50%;background:${p.color}"></span>${p.seriesName}: ${val}</div>`
        }
        return tip
      }
    },
    legend: { show: false },
    grid: { top: 10, right: 10, bottom: 38, left: 50 },
    xAxis: {
      type: 'category', boundaryGap: false, data: labels,
      axisLine: { show: false }, axisTick: { show: false },
      axisLabel: { color: tc.textColor, fontSize: 10, margin: 12, interval: getXAxisInterval(labels.length) }
    },
    yAxis: {
      type: 'value', axisLine: { show: false }, axisTick: { show: false },
      splitLine: { lineStyle: { color: tc.gridColor, type: 'dashed' } },
      axisLabel: { color: tc.textColor, fontSize: 11, formatter: '{value} MB' }
    },
    series
  }, forceReplace ? { replaceMerge: ['series'] } : { notMerge: false, lazyUpdate: true })
}

function updateNetworkChart() {
  if (!networkChart) return
  const tc = getThemeColors()
  const colors = getColors()
  const isAppend = isRealtimeRange()
  const labels = getChartLabels()
  const rxData = windowData(isAppend ? store.networkRxHistory.map(h => h.value) : historyNetRx.value)
  const txData = windowData(isAppend ? store.networkTxHistory.map(h => h.value) : historyNetTx.value)

  networkChart.setOption({
    tooltip: {
      trigger: 'axis', axisPointer: { type: 'cross' }, backgroundColor: tc.tooltipBg, borderColor: tc.tooltipBorder,
      textStyle: { color: tc.tooltipText, fontSize: 12 },
      formatter: (params: any) => params.map((p: any) => `${p.seriesName}: ${formatRate(p.value)}`).join('<br/>')
    },
    legend: { show: false },
    grid: { top: 10, right: 10, bottom: 38, left: 50 },
    xAxis: {
      type: 'category', boundaryGap: false, data: labels,
      axisLine: { show: false }, axisTick: { show: false },
      axisLabel: { color: tc.textColor, fontSize: 10, margin: 12, interval: getXAxisInterval(labels.length) }
    },
    yAxis: {
      type: 'value', axisLine: { show: false }, axisTick: { show: false },
      splitLine: { lineStyle: { color: tc.gridColor, type: 'dashed' } },
      axisLabel: { color: tc.textColor, fontSize: 11, formatter: (v: number) => formatRate(v) }
    },
    series: [
      {
        name: '下行(Rx)', type: 'line', smooth: true, smoothMonotone: 'x', symbol: 'none',
        lineStyle: { color: colors[0], width: 2 }, itemStyle: { color: colors[0] },
        areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [{ offset: 0, color: colors[0] + (themeStore.isDark() ? '33' : '1a') }, { offset: 1, color: 'transparent' }]) },
        data: rxData
      },
      {
        name: '上行(Tx)', type: 'line', smooth: true, smoothMonotone: 'x', symbol: 'none',
        lineStyle: { color: colors[1], width: 2 }, itemStyle: { color: colors[1] },
        areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [{ offset: 0, color: colors[1] + (themeStore.isDark() ? '33' : '1a') }, { offset: 1, color: 'transparent' }]) },
        data: txData
      }
    ]
  })
}

function updateDiskIOChart() {
  if (!diskIOChart) return
  const tc = getThemeColors()
  const colors = getColors()
  const isAppend = isRealtimeRange()
  const labels = getChartLabels()
  const readData = windowData(isAppend ? store.diskReadHistory.map(h => h.value) : historyDiskRead.value)
  const writeData = windowData(isAppend ? store.diskWriteHistory.map(h => h.value) : historyDiskWrite.value)

  diskIOChart.setOption({
    tooltip: {
      trigger: 'axis', axisPointer: { type: 'cross' }, backgroundColor: tc.tooltipBg, borderColor: tc.tooltipBorder,
      textStyle: { color: tc.tooltipText, fontSize: 12 },
      formatter: (params: any) => params.map((p: any) => `${p.seriesName}: ${formatRate(p.value)}`).join('<br/>')
    },
    legend: { show: false },
    grid: { top: 10, right: 10, bottom: 38, left: 50 },
    xAxis: {
      type: 'category', boundaryGap: false, data: labels,
      axisLine: { show: false }, axisTick: { show: false },
      axisLabel: { color: tc.textColor, fontSize: 10, margin: 12, interval: getXAxisInterval(labels.length) }
    },
    yAxis: {
      type: 'value', axisLine: { show: false }, axisTick: { show: false },
      splitLine: { lineStyle: { color: tc.gridColor, type: 'dashed' } },
      axisLabel: { color: tc.textColor, fontSize: 11, formatter: (v: number) => formatRate(v) }
    },
    series: [
      {
        name: '读取(Read)', type: 'line', smooth: true, smoothMonotone: 'x', symbol: 'none',
        lineStyle: { color: colors[6], width: 2 }, itemStyle: { color: colors[6] },
        areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [{ offset: 0, color: colors[6] + (themeStore.isDark() ? '33' : '1a') }, { offset: 1, color: 'transparent' }]) },
        data: readData
      },
      {
        name: '写入(Write)', type: 'line', smooth: true, smoothMonotone: 'x', symbol: 'none',
        lineStyle: { color: colors[4], width: 2 }, itemStyle: { color: colors[4] },
        areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [{ offset: 0, color: colors[4] + (themeStore.isDark() ? '33' : '1a') }, { offset: 1, color: 'transparent' }]) },
        data: writeData
      }
    ]
  })
}

function updateDiskUsageChart() {
  if (!diskUsageChart) return
  const tc = getThemeColors()
  const colors = getColors()
  const isAppend = isRealtimeRange()
  const labels = getChartLabels()
  const data = windowData(isAppend ? store.diskUsedPercentHistory.map(h => h.value) : historyDiskUsedPercent.value)

  diskUsageChart.setOption({
    tooltip: {
      trigger: 'axis', axisPointer: { type: 'cross' }, backgroundColor: tc.tooltipBg, borderColor: tc.tooltipBorder,
      textStyle: { color: tc.tooltipText, fontSize: 12 },
      formatter: (params: any) => params.map((p: any) => `${p.seriesName}: ${p.value.toFixed(1)}%`).join('<br/>')
    },
    legend: { show: false },
    grid: { top: 10, right: 10, bottom: 38, left: 40 },
    xAxis: {
      type: 'category', boundaryGap: false, data: labels,
      axisLine: { show: false }, axisTick: { show: false },
      axisLabel: { color: tc.textColor, fontSize: 10, margin: 12, interval: getXAxisInterval(labels.length) }
    },
    yAxis: {
      type: 'value', min: 0, max: 100,
      axisLine: { show: false }, axisTick: { show: false },
      splitLine: { lineStyle: { color: tc.gridColor, type: 'dashed' } },
      axisLabel: { color: tc.textColor, fontSize: 11, formatter: '{value}%' }
    },
    series: [
      {
        name: '磁盘使用率', type: 'line', smooth: true, smoothMonotone: 'x', symbol: 'none',
        lineStyle: { color: colors[0], width: 2 }, itemStyle: { color: colors[0] },
        areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [{ offset: 0, color: colors[0] + (themeStore.isDark() ? '33' : '1a') }, { offset: 1, color: 'transparent' }]) },
        data
      }
    ]
  })
}

function updateLoadChart() {
  if (!loadChart) return
  const tc = getThemeColors()
  const colors = getColors()
  const isAppend = isRealtimeRange()
  const labels = getChartLabels()
  const l1 = windowData(isAppend ? store.loadAvg1History.map(h => h.value) : historyLoad1.value)
  const l5 = windowData(isAppend ? store.loadAvg5History.map(h => h.value) : historyLoad5.value)
  const l15 = windowData(isAppend ? store.loadAvg15History.map(h => h.value) : historyLoad15.value)

  loadChart.setOption({
    tooltip: {
      trigger: 'axis', axisPointer: { type: 'cross' }, backgroundColor: tc.tooltipBg, borderColor: tc.tooltipBorder,
      textStyle: { color: tc.tooltipText, fontSize: 12 },
      formatter: (params: any) => {
        let tip = `<div style="font-size:11px;margin-bottom:4px">${params[0]?.axisValue || ''}</div>`
        for (const p of params) {
          tip += `<div style="display:flex;align-items:center;gap:6px"><span style="display:inline-block;width:8px;height:8px;border-radius:50%;background:${p.color}"></span>${p.seriesName}: ${p.value.toFixed(2)}</div>`
        }
        return tip
      }
    },
    legend: { show: false },
    grid: { top: 10, right: 10, bottom: 38, left: 40 },
    xAxis: {
      type: 'category', boundaryGap: false, data: labels,
      axisLine: { show: false }, axisTick: { show: false },
      axisLabel: { color: tc.textColor, fontSize: 10, margin: 12, interval: getXAxisInterval(labels.length) }
    },
    yAxis: {
      type: 'value', axisLine: { show: false }, axisTick: { show: false },
      splitLine: { lineStyle: { color: tc.gridColor, type: 'dashed' } },
      axisLabel: { color: tc.textColor, fontSize: 11 }
    },
    series: [
      {
        name: 'Load 1', type: 'line', smooth: true, smoothMonotone: 'x', symbol: 'none',
        lineStyle: { color: colors[0], width: 2 }, itemStyle: { color: colors[0] },
        data: l1
      },
      {
        name: 'Load 5', type: 'line', smooth: true, smoothMonotone: 'x', symbol: 'none',
        lineStyle: { color: colors[1], width: 2 }, itemStyle: { color: colors[1] },
        data: l5
      },
      {
        name: 'Load 15', type: 'line', smooth: true, smoothMonotone: 'x', symbol: 'none',
        lineStyle: { color: colors[4], width: 2 }, itemStyle: { color: colors[4] },
        data: l15
      }
    ]
  })
}

function updateTempChart() {
  if (!tempChart) return
  const tc = getThemeColors()
  const colors = getColors()
  const isAppend = isRealtimeRange()
  const labels = getChartLabels()
  const data = windowData(isAppend ? store.temperatureHistory.map(h => h.value) : historyTemperature.value.filter(v => v >= 0))

  tempChart.setOption({
    tooltip: {
      trigger: 'axis', axisPointer: { type: 'cross' }, backgroundColor: tc.tooltipBg, borderColor: tc.tooltipBorder,
      textStyle: { color: tc.tooltipText, fontSize: 12 },
      formatter: (params: any) => {
        return params.map((p: any) => `${p.seriesName}: ${p.value.toFixed(1)}°C`).join('<br/>')
      }
    },
    legend: { show: false },
    grid: { top: 10, right: 10, bottom: 38, left: 40 },
    xAxis: {
      type: 'category', boundaryGap: false, data: labels.slice(0, data.length),
      axisLine: { show: false }, axisTick: { show: false },
      axisLabel: { color: tc.textColor, fontSize: 10, margin: 12, interval: getXAxisInterval(data.length) }
    },
    yAxis: {
      type: 'value', axisLine: { show: false }, axisTick: { show: false },
      splitLine: { lineStyle: { color: tc.gridColor, type: 'dashed' } },
      axisLabel: { color: tc.textColor, fontSize: 11, formatter: '{value}°C' }
    },
    series: [
      {
        name: '温度', type: 'line', smooth: true, smoothMonotone: 'x', symbol: 'none',
        lineStyle: { color: colors[2], width: 2 }, itemStyle: { color: colors[2] },
        areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [{ offset: 0, color: colors[2] + (themeStore.isDark() ? '33' : '1a') }, { offset: 1, color: 'transparent' }]) },
        data
      }
    ]
  })
}

function updateSwapChart() {
  if (!swapChart) return
  const tc = getThemeColors()
  const isAppend = isRealtimeRange()
  const labels = getChartLabels()
  const data = windowData(isAppend ? store.swapHistory.map(h => h.value) : historySwap.value)

  const orangeColor = themeStore.isDark() ? '#fab387' : '#fe640b'

  swapChart.setOption({
    tooltip: {
      trigger: 'axis', axisPointer: { type: 'cross' }, backgroundColor: tc.tooltipBg, borderColor: tc.tooltipBorder,
      textStyle: { color: tc.tooltipText, fontSize: 12 },
      formatter: (params: any) => {
        return params.map((p: any) => `Swap: ${p.value.toFixed(1)}%`).join('<br/>')
      }
    },
    legend: { show: false },
    grid: { top: 10, right: 10, bottom: 38, left: 40 },
    xAxis: {
      type: 'category', boundaryGap: false, data: labels,
      axisLine: { show: false }, axisTick: { show: false },
      axisLabel: { color: tc.textColor, fontSize: 10, margin: 12, interval: getXAxisInterval(labels.length) }
    },
    yAxis: {
      type: 'value', min: 0, max: 100,
      axisLine: { show: false }, axisTick: { show: false },
      splitLine: { lineStyle: { color: tc.gridColor, type: 'dashed' } },
      axisLabel: { color: tc.textColor, fontSize: 11, formatter: '{value}%' }
    },
    series: [
      {
        name: 'Swap', type: 'line', smooth: true, smoothMonotone: 'x', symbol: 'none',
        lineStyle: { color: orangeColor, width: 2 }, itemStyle: { color: orangeColor },
        areaStyle: { color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [{ offset: 0, color: orangeColor + (themeStore.isDark() ? '33' : '1a') }, { offset: 1, color: 'transparent' }]) },
        data
      }
    ]
  })
}

function updateContainerNetChart(forceReplace = false) {
  if (!containerNetChart) return
  const tc = getThemeColors()
  const colors = getColors()
  const areaOpacity = getAreaOpacity()
  const isAppend = isRealtimeRange()
  const labels = getChartLabels()
  const names: string[] = []
  const series: any[] = []

  if (!isAppend && historyContainers.value.length > 0) {
    historyContainers.value.forEach((c, idx) => {
      const rxData = c.networkRx || []
      const txData = c.networkTx || []
      // Combine Rx + Tx for total per container
      const combined = rxData.map((v, i) => v + (txData[i] || 0))
      names.push(c.name)
      series.push({
        name: c.name, type: 'line', stack: 'net', smooth: true, smoothMonotone: 'x', symbol: 'none',
        areaStyle: { opacity: areaOpacity }, emphasis: { focus: 'series' },
        lineStyle: { width: 1.5, color: colors[idx % colors.length] },
        itemStyle: { color: colors[idx % colors.length] },
        data: alignToLabels(combined, labels.length)
      })
    })
  } else {
    const entries = Array.from(store.containerHistory.entries())
    entries.forEach(([id, hist], idx) => {
      const name = store.containerNames.get(id) || id.substring(0, 8)
      // Combine Rx + Tx
      const combined = windowData(hist.networkRxHistory.map((v, i) => v + (hist.networkTxHistory[i] || 0)))
      names.push(name)
      series.push({
        name, type: 'line', stack: 'net', smooth: true, smoothMonotone: 'x', symbol: 'none',
        areaStyle: { opacity: areaOpacity }, emphasis: { focus: 'series' },
        lineStyle: { width: 1.5, color: colors[idx % colors.length] },
        itemStyle: { color: colors[idx % colors.length] },
        data: alignToLabels(combined, labels.length)
      })
    })
  }

  containerNetChart.setOption({
    color: colors,
    tooltip: {
      trigger: 'axis', axisPointer: { type: 'cross' },
      backgroundColor: tc.tooltipBg, borderColor: tc.tooltipBorder,
      textStyle: { color: tc.tooltipText, fontSize: 12 },
      formatter: (params: any) => {
        let tip = `<div style="font-size:11px;margin-bottom:4px">${params[0]?.axisValue || ''}</div>`
        for (const p of params) {
          tip += `<div style="display:flex;align-items:center;gap:6px"><span style="display:inline-block;width:8px;height:8px;border-radius:50%;background:${p.color}"></span>${p.seriesName}: ${formatRate(p.value)}</div>`
        }
        return tip
      }
    },
    legend: { show: false },
    grid: { top: 10, right: 10, bottom: 38, left: 50 },
    xAxis: {
      type: 'category', boundaryGap: false, data: labels,
      axisLine: { show: false }, axisTick: { show: false },
      axisLabel: { color: tc.textColor, fontSize: 10, margin: 12, interval: getXAxisInterval(labels.length) }
    },
    yAxis: {
      type: 'value', axisLine: { show: false }, axisTick: { show: false },
      splitLine: { lineStyle: { color: tc.gridColor, type: 'dashed' } },
      axisLabel: { color: tc.textColor, fontSize: 11, formatter: (v: number) => formatRate(v) }
    },
    series
  }, forceReplace ? { replaceMerge: ['series'] } : { notMerge: false, lazyUpdate: true })
}

function updateAllCharts(forceReplace = false) {
  updateSysCpuChart()
  updateSysMemChart()
  updateStackedCpuChart(forceReplace)
  updateStackedMemChart(forceReplace)
  updateNetworkChart()
  updateDiskIOChart()
  updateDiskUsageChart()
  updateLoadChart()
  updateTempChart()
  updateSwapChart()
  updateContainerNetChart(forceReplace)
}

// Watch for data changes (SSE pushes at 1/sec, no client throttle needed)
watch(() => store.dataVersion, () => {
  if (historyLoading.value || !isRealtimeRange()) return
  updateAllCharts()
})

// Watch for theme changes
watch(() => themeStore.mode, () => {
  setTimeout(updateAllCharts, 100)
})

// Watch layout/tab changes to resize charts
watch([displayMode, chartWidth, activeTab], () => {
  nextTick(() => handleResize())
})

// Watch temperature visibility to init/dispose chart
watch(showTemperature, (val) => {
  if (val && !tempChart && tempChartRef.value) {
    tempChart = echarts.init(tempChartRef.value)
    updateTempChart()
  } else if (!val && tempChart) {
    tempChart.dispose()
    tempChart = null
  }
})

// Watch swap visibility to init/resize chart when it becomes visible
watch(showSwap, (val) => {
  if (val) {
    nextTick(() => {
      if (!swapChart && swapChartRef.value) {
        swapChart = echarts.init(swapChartRef.value)
      }
      if (swapChart) {
        swapChart.resize()
        updateSwapChart()
      }
    })
  }
})

function handleResize() {
  sysCpuChart?.resize()
  sysMemChart?.resize()
  cpuStackChart?.resize()
  memStackChart?.resize()
  networkChart?.resize()
  diskIOChart?.resize()
  diskUsageChart?.resize()
  loadChart?.resize()
  tempChart?.resize()
  swapChart?.resize()
  containerNetChart?.resize()
}

onMounted(async () => {
  // Set initial maxHistorySize for 1m mode (1.5x window)
  store.setMaxHistorySize(90)

  // 0. Init ECharts instances IMMEDIATELY (DOM is ready after mount)
  await nextTick()
  initChartsIfNeeded()

  // 1. Fire ALL API requests in parallel — don't serialize non-dependent calls
  //    fetchSystemInfo, fetchStats, fetchContainers, fetchDisks are independent
  //    fetchHistoryData is the critical path for chart rendering
  const historyPromise = fetchHistoryData('1m')

  // Fire non-critical fetches concurrently (don't await them before history)
  store.fetchStats()
  store.fetchContainers()
  store.fetchDisks()
  store.fetchSystemInfo()

  // 2. Wait ONLY for history data (charts need this to render)
  await historyPromise

  // 3. Now that charts have data, connect SSE for live updates
  store.connectStatsStream()
  store.setSseAppendEnabled(true)

  window.addEventListener('resize', handleResize)
  document.addEventListener('click', closeAllDropdowns)

  // Refresh disks every 30s
  diskRefreshTimer = setInterval(() => {
    store.fetchDisks()
  }, 30000)
})

onUnmounted(() => {
  store.disconnectStatsStream()
  sysCpuChart?.dispose()
  sysMemChart?.dispose()
  cpuStackChart?.dispose()
  memStackChart?.dispose()
  networkChart?.dispose()
  diskIOChart?.dispose()
  diskUsageChart?.dispose()
  loadChart?.dispose()
  tempChart?.dispose()
  swapChart?.dispose()
  containerNetChart?.dispose()
  window.removeEventListener('resize', handleResize)
  document.removeEventListener('click', closeAllDropdowns)
  if (diskRefreshTimer) clearInterval(diskRefreshTimer)
})
</script>

<style scoped>
.dashboard {
  padding: 24px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

/* ─── Top Bar ─── */
/* Container Stats Bar */
.container-stats-cards {
  display: flex;
  gap: 12px;
}
.stat-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  background: var(--bg-secondary);
  border-radius: 8px;
  padding: 12px 20px;
  min-width: 100px;
}
.stat-card-value {
  font-size: 24px;
  font-weight: 700;
  color: var(--text-primary);
  font-variant-numeric: tabular-nums;
  line-height: 1.2;
}
.stat-card-value.green { color: #22c55e; }
.stat-card-value.red { color: #ef4444; }
.stat-card-value.blue { color: #3b82f6; }
.stat-card-label {
  font-size: 12px;
  color: var(--text-muted);
  margin-top: 4px;
}

.top-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 8px 16px;
  background: var(--bg-secondary);
  border-radius: 8px;
  min-height: 40px;
}

.device-info {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: var(--text-muted);
  flex-wrap: wrap;
  flex: 1;
  min-width: 200px;
}

.info-loading {
  color: var(--text-muted);
  font-size: 12px;
  opacity: 0.5;
}

.info-item { white-space: nowrap; display: inline-flex; align-items: center; }
.info-icon {
  display: inline-flex;
  align-items: center;
  margin-right: 4px;
}
.info-icon svg {
  width: 14px;
  height: 14px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.5;
  stroke-linecap: round;
  stroke-linejoin: round;
}
.info-sep { opacity: 0.3; margin: 0 2px; }

/* 在线状态小绿点 */
.status-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #a6e3a1;
  display: inline-block;
  margin-right: 8px;
  flex-shrink: 0;
}

.top-bar-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-shrink: 0;
}

/* ─── Dropdown ─── */
.dropdown {
  position: relative;
}

.dropdown-trigger {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 12px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--bg-overlay);
  color: var(--text-secondary);
  font-size: 13px;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.2s;
}
.dropdown-trigger:hover {
  color: var(--text-primary);
  border-color: var(--text-muted);
}

.trigger-icon {
  display: inline-flex;
  align-items: center;
  margin-right: 2px;
}
.trigger-icon svg {
  width: 14px;
  height: 14px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.5;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.dd-arrow {
  font-size: 10px;
  opacity: 0.6;
}

.dropdown-menu {
  position: absolute;
  top: calc(100% + 4px);
  right: 0;
  min-width: 140px;
  background: var(--bg-surface);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 4px;
  z-index: 100;
  box-shadow: 0 8px 24px rgba(0,0,0,0.3);
}

.dropdown-item {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 7px 12px;
  border: none;
  border-radius: 5px;
  background: transparent;
  color: var(--text-secondary);
  font-size: 13px;
  cursor: pointer;
  text-align: left;
  transition: all 0.15s;
}
.dropdown-item:hover {
  background: var(--bg-hover);
  color: var(--text-primary);
}
.dropdown-item.selected {
  color: var(--accent-blue);
  background: rgba(137,180,250,0.1);
}

.dd-group-title {
  padding: 6px 12px 4px;
  font-size: 11px;
  font-weight: 600;
  color: var(--text-muted);
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.dd-divider {
  height: 1px;
  background: var(--border);
  margin: 4px 8px;
}

.radio {
  display: inline-block;
  width: 14px;
  height: 14px;
  border-radius: 50%;
  border: 2px solid var(--text-muted);
  position: relative;
  flex-shrink: 0;
}
.radio.on {
  border-color: var(--accent-blue);
}
.radio.on::after {
  content: '';
  position: absolute;
  top: 2px;
  left: 2px;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--accent-blue);
}

/* ─── Tab Bar ─── */
.tab-bar {
  display: flex;
  gap: 0;
  border-bottom: 1px solid var(--border);
  padding: 0 4px;
}

.tab-btn {
  display: inline-flex;
  align-items: center;
  padding: 8px 20px;
  border: none;
  border-bottom: 2px solid transparent;
  background: transparent;
  color: var(--text-muted);
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
}
.tab-btn:hover {
  color: var(--text-primary);
}
.tab-btn.active {
  color: var(--accent-blue);
  border-bottom-color: var(--accent-blue);
}
.tab-icon {
  display: inline-flex;
  align-items: center;
  margin-right: 4px;
}
.tab-icon svg {
  width: 14px;
  height: 14px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.5;
  stroke-linecap: round;
  stroke-linejoin: round;
}

/* ─── Chart Grid ─── */
.chart-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 16px;
}
.chart-grid.grid-full {
  grid-template-columns: 1fr;
}

.chart-card-full {
  grid-column: 1 / -1;
}

.chart-card {
  background: var(--bg-overlay);
  border-radius: 12px;
  padding: 16px;
}

.chart-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 8px;
}

.chart-title {
  font-size: 1.3rem;
  font-weight: 700;
  color: var(--text-primary);
  margin: 0;
  margin-bottom: 2px;
}

.chart-description {
  font-size: 0.85rem;
  color: #a6adc8;
  margin: 0;
  margin-bottom: 4px;
}

.chart-value {
  font-size: 14px;
  font-weight: 600;
}

.chart-value.green { color: var(--accent-green); }
.chart-value.blue { color: var(--accent-blue); }
.chart-value.peach { color: var(--accent-peach); }

.chart-value-group {
  display: flex;
  gap: 12px;
}

.chart-mini {
  font-size: 12px;
  font-weight: 500;
}
.chart-mini.blue { color: var(--accent-blue); }
.chart-mini.green { color: var(--accent-green); }
.chart-mini.teal { color: var(--accent-teal); }
.chart-mini.peach { color: var(--accent-peach); }

.chart-area {
  height: 267px;
}

.chart-wrapper {
  position: relative;
}

.chart-loading-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-overlay);
  opacity: 0.8;
  z-index: 10;
  border-radius: 8px;
}

/* Loading Spinner */
.chart-loading {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 267px;
  color: var(--text-muted);
  gap: 8px;
}

.loading-spinner {
  width: 24px;
  height: 24px;
  border: 3px solid var(--border);
  border-top-color: var(--accent-blue);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

/* Temperature Unavailable */
.temp-unavailable {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 200px;
  color: var(--text-muted);
  gap: 8px;
}

.temp-unavailable span {
  font-size: 13px;
  font-weight: 500;
}

.temp-unavailable-hint {
  font-size: 11px !important;
  font-weight: 400 !important;
  opacity: 0.7;
}

/* Disk Partitions Compact Text */
.disk-partitions-compact {
  display: flex;
  flex-wrap: wrap;
  gap: 8px 16px;
  padding-top: 8px;
  border-top: 1px solid var(--border);
  margin-top: 8px;
}

.disk-partition-item {
  font-size: 11px;
  color: var(--text-muted);
}

/* Container Table - full width */
.container-card {
  grid-column: 1 / -1;
}

.container-table-wrapper {
  overflow-x: auto;
}

.container-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
}

.container-table thead th {
  text-align: left;
  padding: 8px 10px;
  color: var(--text-muted);
  font-weight: 500;
  font-size: 11px;
  border-bottom: 1px solid var(--border);
  white-space: nowrap;
}

.container-table tbody tr {
  transition: background 0.15s;
}

.container-table tbody tr:hover {
  background: var(--bg-hover);
}

.container-table tbody td {
  padding: 8px 10px;
  color: var(--text-secondary);
  white-space: nowrap;
  vertical-align: middle;
  border-bottom: 1px solid var(--border);
}

.cell-name {
  display: flex;
  align-items: center;
  gap: 8px;
}

.cell-net {
  display: flex;
  flex-direction: row;
  align-items: center;
  gap: 8px;
  white-space: nowrap;
}

.net-rx { color: var(--accent-blue); font-size: 11px; }
.net-tx { color: var(--accent-green); font-size: 11px; }

.cell-image {
  max-width: 180px;
  overflow: hidden;
  text-overflow: ellipsis;
}

.cell-ports {
  max-width: 160px;
  overflow: hidden;
  text-overflow: ellipsis;
  font-size: 11px;
  color: var(--text-muted);
}

.health-badge {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 10px;
  font-size: 11px;
  font-weight: 500;
}

.health-badge.healthy { background: rgba(166,227,161,0.15); color: var(--accent-green); }
.health-badge.unhealthy { background: rgba(243,139,168,0.15); color: var(--accent-red); }
.health-badge.starting { background: rgba(249,226,175,0.15); color: var(--accent-yellow); }
.health-badge.stopped { background: rgba(108,112,134,0.15); color: var(--text-muted); }
.health-badge.none { background: rgba(108,112,134,0.1); color: var(--text-muted); }

.state-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex-shrink: 0;
}

.state-dot.running { background: var(--accent-green); box-shadow: 0 0 6px rgba(166,227,161,0.4); }
.state-dot.exited { background: var(--accent-red); }
.state-dot.paused { background: var(--accent-yellow); }

.container-name {
  font-size: 12px;
  font-weight: 500;
  color: var(--text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.empty-state {
  text-align: center;
  padding: 24px;
  color: var(--text-muted);
  font-size: 13px;
}

@media (max-width: 1024px) {
  .chart-grid {
    grid-template-columns: 1fr;
  }
  .top-bar {
    flex-wrap: wrap;
  }
}

@media (max-width: 768px) {
  .chart-grid {
    grid-template-columns: 1fr;
  }
}
</style>

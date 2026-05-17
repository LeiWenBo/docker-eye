import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export interface ContainerPort {
  privatePort: number
  publicPort?: number
  ip?: string
  type: string
}

export interface Container {
  id: string
  name: string
  image: string
  status: string
  state: string
  cpu: number
  memory: number
  memoryLimit: number
  networkRx: number
  networkTx: number
  health: string
  ports: ContainerPort[]
  created: string
  composeProject: string
  composeWorkingDir: string
  composeService: string
}

export interface SystemStats {
  totalContainers: number
  running: number
  stopped: number
  images: number
  cpuPercent: number
  memPercent: number
  memUsed: number
  memTotal: number
  timestamp: string
}

export interface DockerImage {
  id: string
  name: string
  tag: string
  size: number
  created: string
}

export interface DiskInfo {
  mountpoint: string
  device: string
  fstype: string
  total: number
  used: number
  free: number
  usedPercent: number
}

export interface ContainerHistoryEntry {
  cpuHistory: number[]
  memHistory: number[]
  networkRxHistory: number[]
  networkTxHistory: number[]
}

export interface StatsStreamEvent {
  containers: Array<{ id: string; name: string; cpu: number; memory: number; networkRx?: number; networkTx?: number }>
  imageCount?: number
  system: {
    cpuPercent: number
    memPercent: number
    memUsed: number
    memTotal: number
    swapPercent?: number
    swapUsed?: number
    swapTotal?: number
    loadAvg1?: number
    loadAvg5?: number
    loadAvg15?: number
    diskReadRate?: number
    diskWriteRate?: number
    diskUsedPercent?: number
    networkRxRate?: number
    networkTxRate?: number
    temperature?: number
  }
  timestamp: string
}

export const useContainerStore = defineStore('containers', () => {
  const containers = ref<Container[]>([])
  const systemStats = ref<SystemStats | null>(null)
  const images = ref<DockerImage[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)
  const disks = ref<DiskInfo[]>([])

  let statsEventSource: EventSource | null = null
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null
  let reconnectAttempts = 0
  const MAX_RECONNECT_DELAY = 10000  // 最大10秒

  // System history - time-series arrays with {time, value}
  const cpuHistory = ref<Array<{ time: string; value: number }>>([])
  const memHistory = ref<Array<{ time: string; value: number }>>([])
  const networkRxHistory = ref<Array<{ time: string; value: number }>>([])
  const networkTxHistory = ref<Array<{ time: string; value: number }>>([])
  const diskReadHistory = ref<Array<{ time: string; value: number }>>([])
  const diskWriteHistory = ref<Array<{ time: string; value: number }>>([])
  const diskUsedPercentHistory = ref<Array<{ time: string; value: number }>>([])
  const loadAvg1History = ref<Array<{ time: string; value: number }>>([])
  const loadAvg5History = ref<Array<{ time: string; value: number }>>([])
  const loadAvg15History = ref<Array<{ time: string; value: number }>>([])
  const temperatureHistory = ref<Array<{ time: string; value: number }>>([])
  const swapHistory = ref<Array<{ time: string; value: number }>>([])
  const timeLabels = ref<string[]>([])

  // Load averages (current values)
  const loadAvg = ref<{ load1: number; load5: number; load15: number }>({ load1: 0, load5: 0, load15: 0 })

  // Temperature current value (-1 means unavailable)
  const temperature = ref<number>(-1)

  // System info
  const systemInfo = ref<any>(null)
  const swapTotal = ref<number>(0)

  // Per-container history for stacked charts
  const containerHistory = ref<Map<string, ContainerHistoryEntry>>(new Map())
  const containerNames = ref<Map<string, string>>(new Map()) // id -> name

  // SSE append mode control
  const sseAppendEnabled = ref(true)
  // Reactive counter incremented on each SSE data append — used by Dashboard watch
  const dataVersion = ref(0)
  // Max number of points to keep in store (display window size).
  // Store keeps up to maxHistorySize * 2 points; windowData() slices to maxHistorySize for display.
  const maxHistorySize = ref(90)

  // Image count (from /api/stats or SSE)
  const imageCount = ref(0)

  const runningCount = computed(() => containers.value.filter(c => c.state === 'running').length)
  const stoppedCount = computed(() => containers.value.filter(c => c.state === 'exited').length)

  async function fetchStats() {
    try {
      const res = await fetch('/api/stats')
      if (res.ok) {
        const data = await res.json()
        systemStats.value = data
        if (data.images !== undefined) {
          imageCount.value = data.images
        }
      }
    } catch (e) {
      console.error('Failed to fetch stats:', e)
    }
  }

  async function fetchContainers() {
    loading.value = true
    try {
      const res = await fetch('/api/containers')
      if (res.ok) {
        containers.value = await res.json()
      }
    } catch (e) {
      error.value = 'Failed to fetch containers'
      console.error(e)
    } finally {
      loading.value = false
    }
  }

  async function fetchImages() {
    try {
      const res = await fetch('/api/images')
      if (res.ok) {
        images.value = await res.json()
      }
    } catch (e) {
      console.error('Failed to fetch images:', e)
    }
  }

  async function fetchDisks() {
    try {
      const res = await fetch('/api/system/disks')
      if (res.ok) {
        const data = await res.json()
        disks.value = data.disks || data || []
      }
    } catch (e) {
      console.error('Failed to fetch disks:', e)
    }
  }

  async function fetchSystemInfo() {
    try {
      const res = await fetch('/api/system/info')
      if (res.ok) {
        systemInfo.value = await res.json()
      }
    } catch (e) {
      console.error('Failed to fetch system info:', e)
    }
  }

  function connectStatsStream() {
    // Always close existing connection first to avoid duplicates
    if (statsEventSource) {
      statsEventSource.close()
      statsEventSource = null
    }

    // 清除重连定时器
    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }

    console.log('[SSE] Creating new EventSource connection...')
    statsEventSource = new EventSource('/api/stats/stream')

    statsEventSource.onopen = () => {
      console.log('[SSE] Connected successfully')
      reconnectAttempts = 0  // 连接成功，重置重试计数
    }

    statsEventSource.onmessage = (event) => {
      try {
        const data: StatsStreamEvent = JSON.parse(event.data)
        const now = data.timestamp || new Date().toISOString()

        // Update image count
        if (data.imageCount !== undefined) {
          imageCount.value = data.imageCount
        }

        // Update container stats in place
        if (data.containers) {
          for (const update of data.containers) {
            const container = containers.value.find(c => c.id === update.id)
            if (container) {
              container.cpu = update.cpu
              container.memory = update.memory
            }
            containerNames.value.set(update.id, update.name)
          }
        }

        // Update system stats
        if (data.system) {
          if (systemStats.value) {
            systemStats.value.cpuPercent = data.system.cpuPercent
            systemStats.value.memPercent = data.system.memPercent
            systemStats.value.memUsed = data.system.memUsed
            systemStats.value.memTotal = data.system.memTotal
          }

          // Load averages current values
          loadAvg.value = {
            load1: data.system.loadAvg1 ?? 0,
            load5: data.system.loadAvg5 ?? 0,
            load15: data.system.loadAvg15 ?? 0
          }

          // Temperature current value
          temperature.value = data.system.temperature ?? -1

          // If SSE append is enabled, append data to history arrays
          if (sseAppendEnabled.value) {
            appendSSEData(data, now)
          }
        }
      } catch (e) {
        console.error('[SSE] Failed to parse stats stream:', e)
      }
    }

    statsEventSource.onerror = (e) => {
      console.warn('[SSE] Connection error, readyState:', statsEventSource?.readyState)
      // Only reconnect manually if connection is fully closed (CLOSED=2)
      // If readyState is CONNECTING(0), browser is already trying to reconnect
      if (statsEventSource?.readyState === EventSource.CLOSED) {
        statsEventSource.close()
        statsEventSource = null

        // 指数退避重连：1s → 2s → 4s → 8s → 10s(max)
        const delay = Math.min(1000 * Math.pow(2, reconnectAttempts), MAX_RECONNECT_DELAY)
        reconnectAttempts++
        console.log(`[SSE] Will reconnect in ${delay}ms (attempt ${reconnectAttempts})`)

        reconnectTimer = setTimeout(() => {
          connectStatsStream()
        }, delay)
      }
    }
  }

  function appendSSEData(data: StatsStreamEvent, now: string) {
    const d = new Date(now)
    const timeLabel = `${d.getHours()}:${String(d.getMinutes()).padStart(2, '0')}:${String(d.getSeconds()).padStart(2, '0')}`

    // Time labels
    timeLabels.value.push(timeLabel)

    // CPU/Mem
    cpuHistory.value.push({ time: now, value: data.system.cpuPercent })
    memHistory.value.push({ time: now, value: data.system.memPercent })

    // Network
    networkRxHistory.value.push({ time: now, value: data.system.networkRxRate ?? 0 })
    networkTxHistory.value.push({ time: now, value: data.system.networkTxRate ?? 0 })

    // Disk IO
    diskReadHistory.value.push({ time: now, value: data.system.diskReadRate ?? 0 })
    diskWriteHistory.value.push({ time: now, value: data.system.diskWriteRate ?? 0 })

    // Disk used percent
    diskUsedPercentHistory.value.push({ time: now, value: data.system.diskUsedPercent ?? 0 })

    // Load averages history
    loadAvg1History.value.push({ time: now, value: data.system.loadAvg1 ?? 0 })
    loadAvg5History.value.push({ time: now, value: data.system.loadAvg5 ?? 0 })
    loadAvg15History.value.push({ time: now, value: data.system.loadAvg15 ?? 0 })

    // Temperature history
    if ((data.system.temperature ?? -1) >= 0) {
      temperatureHistory.value.push({ time: now, value: data.system.temperature! })
    }

    // Swap history - always push to keep aligned with timeLabels
    swapTotal.value = data.system.swapTotal ?? 0
    swapHistory.value.push({ time: now, value: data.system.swapPercent ?? 0 })

    // Per-container history
    if (data.containers) {
      for (const update of data.containers) {
        if (!containerHistory.value.has(update.id)) {
          containerHistory.value.set(update.id, {
            cpuHistory: new Array(Math.max(0, timeLabels.value.length - 1)).fill(0),
            memHistory: new Array(Math.max(0, timeLabels.value.length - 1)).fill(0),
            networkRxHistory: new Array(Math.max(0, timeLabels.value.length - 1)).fill(0),
            networkTxHistory: new Array(Math.max(0, timeLabels.value.length - 1)).fill(0)
          })
        }
        const hist = containerHistory.value.get(update.id)!
        hist.cpuHistory.push(update.cpu)
        hist.memHistory.push(update.memory)
        hist.networkRxHistory.push(update.networkRx ?? 0)
        hist.networkTxHistory.push(update.networkTx ?? 0)
      }
    }

    // Signal data version change for watcher reactivity
    dataVersion.value++

    // Trim by point count: keep at most maxHistorySize * 2 points in store.
    // windowData() in Dashboard handles display-time slicing to maxHistorySize.
    // This ensures the raw store arrays grow freely during normal operation
    // and only get trimmed when they exceed a generous upper bound.
    const maxStoreSize = maxHistorySize.value * 2
    if (cpuHistory.value.length > maxStoreSize) {
      const trim = cpuHistory.value.length - maxStoreSize
      timeLabels.value.splice(0, trim)
      cpuHistory.value.splice(0, trim)
      memHistory.value.splice(0, trim)
      networkRxHistory.value.splice(0, trim)
      networkTxHistory.value.splice(0, trim)
      diskReadHistory.value.splice(0, trim)
      diskWriteHistory.value.splice(0, trim)
      diskUsedPercentHistory.value.splice(0, trim)
      loadAvg1History.value.splice(0, trim)
      loadAvg5History.value.splice(0, trim)
      loadAvg15History.value.splice(0, trim)
      temperatureHistory.value.splice(0, Math.min(trim, temperatureHistory.value.length))
      swapHistory.value.splice(0, Math.min(trim, swapHistory.value.length))
      containerHistory.value.forEach((hist) => {
        if (hist.cpuHistory.length > trim) hist.cpuHistory.splice(0, trim)
        if (hist.memHistory.length > trim) hist.memHistory.splice(0, trim)
        if (hist.networkRxHistory.length > trim) hist.networkRxHistory.splice(0, trim)
        if (hist.networkTxHistory.length > trim) hist.networkTxHistory.splice(0, trim)
      })
    }
  }

  function setSseAppendEnabled(enabled: boolean) {
    sseAppendEnabled.value = enabled
  }

  function setMaxHistorySize(size: number) {
    maxHistorySize.value = size
  }

  function disconnectStatsStream() {
    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
    reconnectAttempts = 0
    if (statsEventSource) {
      statsEventSource.close()
      statsEventSource = null
    }
  }

  async function containerAction(id: string, action: 'start' | 'stop' | 'restart') {
    try {
      const res = await fetch(`/api/containers/${id}/${action}`, { method: 'POST' })
      const data = await res.json()
      if (data.success) {
        await fetchContainers()
      }
      return data
    } catch (e) {
      console.error(`Failed to ${action} container:`, e)
      return { success: false, message: `Failed to ${action} container` }
    }
  }

  async function groupAction(project: string, action: 'start' | 'stop' | 'restart') {
    try {
      const res = await fetch(`/api/containers/group/${encodeURIComponent(project)}/${action}`, { method: 'POST' })
      const data = await res.json()
      if (data.success) {
        await fetchContainers()
      }
      return data
    } catch (e) {
      console.error(`Failed to ${action} group ${project}:`, e)
      return { success: false, message: `Failed to ${action} group` }
    }
  }

  return {
    containers,
    systemStats,
    images,
    imageCount,
    disks,
    loading,
    error,
    cpuHistory,
    memHistory,
    networkRxHistory,
    networkTxHistory,
    diskReadHistory,
    diskWriteHistory,
    diskUsedPercentHistory,
    loadAvg1History,
    loadAvg5History,
    loadAvg15History,
    temperatureHistory,
    swapHistory,
    swapTotal,
    temperature,
    timeLabels,
    loadAvg,
    containerHistory,
    containerNames,
    systemInfo,
    sseAppendEnabled,
    dataVersion,
    runningCount,
    stoppedCount,
    maxHistorySize,
    fetchStats,
    fetchContainers,
    fetchImages,
    fetchDisks,
    fetchSystemInfo,
    connectStatsStream,
    disconnectStatsStream,
    setSseAppendEnabled,
    setMaxHistorySize,
    containerAction,
    groupAction
  }
})

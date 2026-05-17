<template>
  <div class="containers-page">
    <!-- Header -->
    <div class="page-header">
      <div class="search-box">
        <svg class="search-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="16" height="16">
          <circle cx="11" cy="11" r="8"/>
          <line x1="21" y1="21" x2="16.65" y2="16.65"/>
        </svg>
        <input
          v-model="searchQuery"
          type="text"
          placeholder="搜索容器..."
          class="search-input"
        />
      </div>
      <div class="view-toggle">
        <button
          class="toggle-btn"
          :class="{ active: viewMode === 'list' }"
          @click="viewMode = 'list'"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="16" height="16">
            <line x1="8" y1="6" x2="21" y2="6"/>
            <line x1="8" y1="12" x2="21" y2="12"/>
            <line x1="8" y1="18" x2="21" y2="18"/>
            <line x1="3" y1="6" x2="3.01" y2="6"/>
            <line x1="3" y1="12" x2="3.01" y2="12"/>
            <line x1="3" y1="18" x2="3.01" y2="18"/>
          </svg>
        </button>
        <button
          class="toggle-btn"
          :class="{ active: viewMode === 'grid' }"
          @click="viewMode = 'grid'"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="16" height="16">
            <rect x="3" y="3" width="7" height="7"/>
            <rect x="14" y="3" width="7" height="7"/>
            <rect x="3" y="14" width="7" height="7"/>
            <rect x="14" y="14" width="7" height="7"/>
          </svg>
        </button>
      </div>
    </div>

    <!-- Grouped Content -->
    <div v-if="groupedContainers.length === 0" class="empty-row">
      暂无匹配的容器
    </div>

    <div v-for="[project, containers] in groupedContainers" :key="project" class="container-group">
      <!-- Group Header -->
      <div class="group-header" @click="toggleGroup(project)">
        <div class="group-title">
          <svg
            class="collapse-icon"
            :class="{ collapsed: !expandedGroups.has(project) }"
            viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="14" height="14"
          >
            <polyline points="6 9 12 15 18 9"/>
          </svg>
          <span class="group-name">{{ project }}</span>
          <span class="group-count">{{ containers.length }} 容器</span>
          <span class="group-running">{{ getRunningCount(containers) }}/{{ containers.length }} running</span>
        </div>
        <div v-if="project !== '独立容器'" class="group-actions" @click.stop>
          <button
            class="group-action-btn start"
            title="全部启动"
            @click="handleGroupAction(project, 'start')"
            :disabled="groupLoading[project]"
          >
            <svg viewBox="0 0 24 24" fill="currentColor" width="12" height="12">
              <polygon points="5 3 19 12 5 21 5 3"/>
            </svg>
            启动
          </button>
          <button
            class="group-action-btn stop"
            title="全部停止"
            @click="handleGroupAction(project, 'stop')"
            :disabled="groupLoading[project]"
          >
            <svg viewBox="0 0 24 24" fill="currentColor" width="12" height="12">
              <rect x="4" y="4" width="16" height="16"/>
            </svg>
            停止
          </button>
          <button
            class="group-action-btn restart"
            title="全部重启"
            @click="handleGroupAction(project, 'restart')"
            :disabled="groupLoading[project]"
          >
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="12" height="12">
              <polyline points="23 4 23 10 17 10"/>
              <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"/>
            </svg>
            重启
          </button>
        </div>
      </div>

      <!-- Group Body - List View -->
      <div v-show="expandedGroups.has(project)" class="group-body">
        <template v-if="viewMode === 'list'">
          <div
            v-for="(container, idx) in containers"
            :key="container.id"
            class="container-row"
          >
            <span class="tree-line">{{ idx === containers.length - 1 ? '└─' : '├─' }}</span>
            <span class="row-status">
              <span class="state-dot" :class="container.state"></span>
            </span>
            <span class="row-name">
              <router-link :to="`/containers/${container.id}`" class="name-link">
                {{ container.name }}
              </router-link>
            </span>
            <span class="row-image">{{ container.image }}</span>
            <span class="row-state">
              <span class="state-badge" :class="container.state">{{ container.status }}</span>
            </span>
            <span class="row-cpu">{{ container.cpu.toFixed(1) }}%</span>
            <span class="row-mem">{{ formatBytes(container.memory) }}</span>
            <span class="row-actions">
              <div class="action-buttons">
                <button
                  v-if="container.state !== 'running'"
                  class="action-btn start"
                  title="启动"
                  @click="handleAction(container.id, 'start')"
                >
                  <svg viewBox="0 0 24 24" fill="currentColor" width="14" height="14">
                    <polygon points="5 3 19 12 5 21 5 3"/>
                  </svg>
                </button>
                <button
                  v-if="container.state === 'running'"
                  class="action-btn stop"
                  title="停止"
                  @click="handleAction(container.id, 'stop')"
                >
                  <svg viewBox="0 0 24 24" fill="currentColor" width="14" height="14">
                    <rect x="6" y="4" width="4" height="16"/>
                    <rect x="14" y="4" width="4" height="16"/>
                  </svg>
                </button>
                <button
                  class="action-btn restart"
                  title="重启"
                  @click="handleAction(container.id, 'restart')"
                >
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="14" height="14">
                    <polyline points="23 4 23 10 17 10"/>
                    <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"/>
                  </svg>
                </button>
              </div>
            </span>
          </div>
        </template>

        <!-- Group Body - Grid View -->
        <template v-else>
          <div class="grid-container">
            <div
              v-for="container in containers"
              :key="container.id"
              class="grid-card"
            >
              <div class="card-header">
                <span class="state-dot" :class="container.state"></span>
                <router-link :to="`/containers/${container.id}`" class="card-name">
                  {{ container.name }}
                </router-link>
              </div>
              <div class="card-image">{{ container.image }}</div>
              <div class="card-status">{{ container.status }}</div>
              <div class="card-metrics">
                <div class="card-metric">
                  <span class="cm-label">CPU</span>
                  <div class="cm-bar"><div class="cm-fill green" :style="{ width: Math.min(container.cpu, 100) + '%' }"></div></div>
                  <span class="cm-value">{{ container.cpu.toFixed(1) }}%</span>
                </div>
                <div class="card-metric">
                  <span class="cm-label">MEM</span>
                  <div class="cm-bar"><div class="cm-fill blue" :style="{ width: Math.min((container.memory / (container.memoryLimit || 1)) * 100, 100) + '%' }"></div></div>
                  <span class="cm-value">{{ formatBytes(container.memory) }}</span>
                </div>
              </div>
              <div class="card-actions">
                <button
                  v-if="container.state !== 'running'"
                  class="action-btn start"
                  @click="handleAction(container.id, 'start')"
                >启动</button>
                <button
                  v-if="container.state === 'running'"
                  class="action-btn stop"
                  @click="handleAction(container.id, 'stop')"
                >停止</button>
                <button class="action-btn restart" @click="handleAction(container.id, 'restart')">重启</button>
              </div>
            </div>
          </div>
        </template>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, reactive, onMounted } from 'vue'
import { useContainerStore } from '../stores/containers'
import type { Container } from '../stores/containers'

const store = useContainerStore()
const searchQuery = ref('')
const viewMode = ref<'list' | 'grid'>('list')
const expandedGroups = ref<Set<string>>(new Set())
const groupLoading = reactive<Record<string, boolean>>({})

const groupedContainers = computed(() => {
  const q = searchQuery.value.toLowerCase()
  const filtered = q
    ? store.containers.filter(c =>
        c.name.toLowerCase().includes(q) ||
        c.image.toLowerCase().includes(q) ||
        (c.composeProject || '').toLowerCase().includes(q)
      )
    : store.containers

  const groups = new Map<string, Container[]>()

  filtered.forEach(c => {
    const project = c.composeProject || '独立容器'
    if (!groups.has(project)) groups.set(project, [])
    groups.get(project)!.push(c)
  })

  // Sort: compose projects first alphabetically, "独立容器" last
  const sorted = [...groups.entries()].sort((a, b) => {
    if (a[0] === '独立容器') return 1
    if (b[0] === '独立容器') return -1
    return a[0].localeCompare(b[0])
  })

  // Auto-expand groups when search matches
  if (q) {
    sorted.forEach(([project]) => expandedGroups.value.add(project))
  }

  return sorted
})

function getRunningCount(containers: Container[]): number {
  return containers.filter(c => c.state === 'running').length
}

function toggleGroup(project: string) {
  if (expandedGroups.value.has(project)) {
    expandedGroups.value.delete(project)
  } else {
    expandedGroups.value.add(project)
  }
}

function formatBytes(bytes: number): string {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}

async function handleAction(id: string, action: 'start' | 'stop' | 'restart') {
  await store.containerAction(id, action)
}

async function handleGroupAction(project: string, action: 'start' | 'stop' | 'restart') {
  groupLoading[project] = true
  try {
    await store.groupAction(project, action)
  } finally {
    groupLoading[project] = false
  }
}

onMounted(() => {
  store.fetchContainers().then(() => {
    // Default: expand all groups
    groupedContainers.value.forEach(([project]) => {
      expandedGroups.value.add(project)
    })
  })
})
</script>

<style scoped>
.containers-page {
  padding: 24px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.search-box {
  display: flex;
  align-items: center;
  gap: 8px;
  background: var(--bg-overlay);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 8px 14px;
  flex: 1;
  max-width: 360px;
  transition: border-color 0.2s;
}

.search-box:focus-within {
  border-color: var(--accent-blue);
}

.search-icon {
  color: var(--text-muted);
  flex-shrink: 0;
}

.search-input {
  flex: 1;
  color: var(--text-primary);
  font-size: 13px;
}

.search-input::placeholder {
  color: var(--text-muted);
}

.view-toggle {
  display: flex;
  gap: 4px;
  background: var(--bg-overlay);
  border-radius: 8px;
  padding: 4px;
}

.toggle-btn {
  padding: 6px 8px;
  border-radius: 6px;
  color: var(--text-muted);
  transition: all 0.15s;
  display: flex;
  align-items: center;
}

.toggle-btn:hover {
  color: var(--text-primary);
}

.toggle-btn.active {
  background: var(--bg-hover);
  color: var(--accent-blue);
}

/* Group */
.container-group {
  border: 1px solid var(--border);
  border-radius: 8px;
  overflow: hidden;
  background: var(--bg-overlay);
}

.group-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 16px;
  background: var(--bg-overlay);
  cursor: pointer;
  user-select: none;
  transition: background 0.15s;
}

.group-header:hover {
  background: var(--bg-hover);
}

.group-title {
  display: flex;
  align-items: center;
  gap: 8px;
}

.collapse-icon {
  transition: transform 0.2s;
  color: var(--text-muted);
}

.collapse-icon.collapsed {
  transform: rotate(-90deg);
}

.group-name {
  font-weight: 600;
  font-size: 14px;
  color: var(--text-primary);
}

.group-count {
  font-size: 12px;
  color: var(--text-muted);
  background: var(--bg-surface);
  padding: 2px 8px;
  border-radius: 10px;
}

.group-running {
  font-size: 12px;
  color: var(--accent-green);
}

.group-actions {
  display: flex;
  gap: 6px;
}

.group-action-btn {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 4px 10px;
  border-radius: 4px;
  border: 1px solid var(--border);
  background: transparent;
  color: var(--text-secondary);
  cursor: pointer;
  font-size: 12px;
  transition: all 0.15s;
}

.group-action-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.group-action-btn.start:hover:not(:disabled) {
  background: var(--accent-green);
  color: #1e1e2e;
  border-color: var(--accent-green);
}

.group-action-btn.stop:hover:not(:disabled) {
  background: var(--accent-red);
  color: #1e1e2e;
  border-color: var(--accent-red);
}

.group-action-btn.restart:hover:not(:disabled) {
  background: var(--accent-peach);
  color: #1e1e2e;
  border-color: var(--accent-peach);
}

.group-body {
  border-top: 1px solid var(--border);
}

/* List Rows */
.container-row {
  display: grid;
  grid-template-columns: 28px 36px 2fr 2fr 1.5fr 70px 90px 100px;
  padding: 10px 16px;
  align-items: center;
  border-bottom: 1px solid rgba(69,71,90,0.3);
  transition: background 0.15s;
}

.container-row:last-child {
  border-bottom: none;
}

.container-row:hover {
  background: var(--bg-hover);
}

.tree-line {
  font-size: 12px;
  color: var(--text-muted);
  font-family: monospace;
}

.row-status {
  display: flex;
  align-items: center;
  justify-content: center;
}

.row-name, .row-image, .row-state, .row-cpu, .row-mem {
  font-size: 13px;
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.state-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
}

.state-dot.running { background: var(--accent-green); box-shadow: 0 0 6px rgba(166,227,161,0.4); }
.state-dot.exited { background: var(--accent-red); }
.state-dot.paused { background: var(--accent-yellow); }

.name-link {
  color: var(--accent-blue);
  font-weight: 500;
  transition: opacity 0.15s;
}

.name-link:hover {
  opacity: 0.8;
}

.state-badge {
  font-size: 12px;
  padding: 2px 8px;
  border-radius: 4px;
}

.state-badge.running { color: var(--accent-green); background: rgba(166,227,161,0.1); }
.state-badge.exited { color: var(--accent-red); background: rgba(243,139,168,0.1); }
.state-badge.paused { color: var(--accent-yellow); background: rgba(249,226,175,0.1); }

.action-buttons {
  display: flex;
  gap: 6px;
}

.action-btn {
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
  display: flex;
  align-items: center;
  gap: 4px;
  transition: all 0.15s;
}

.action-btn.start {
  color: var(--accent-green);
}
.action-btn.start:hover {
  background: rgba(166,227,161,0.15);
}

.action-btn.stop {
  color: var(--accent-red);
}
.action-btn.stop:hover {
  background: rgba(243,139,168,0.15);
}

.action-btn.restart {
  color: var(--accent-peach);
}
.action-btn.restart:hover {
  background: rgba(250,179,135,0.15);
}

/* Grid */
.grid-container {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
  padding: 16px;
}

.grid-card {
  background: var(--bg-surface);
  border-radius: 12px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  border: 1px solid transparent;
  transition: border-color 0.2s;
}

.grid-card:hover {
  border-color: var(--border);
}

.card-header {
  display: flex;
  align-items: center;
  gap: 8px;
}

.card-name {
  font-size: 14px;
  font-weight: 500;
  color: var(--accent-blue);
}

.card-image {
  font-size: 12px;
  color: var(--text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.card-status {
  font-size: 12px;
  color: var(--text-secondary);
}

.card-metrics {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-top: 4px;
}

.card-metric {
  display: flex;
  align-items: center;
  gap: 8px;
}

.cm-label {
  font-size: 11px;
  color: var(--text-muted);
  width: 28px;
}

.cm-bar {
  flex: 1;
  height: 4px;
  background: var(--bg-base);
  border-radius: 2px;
  overflow: hidden;
}

.cm-fill {
  height: 100%;
  border-radius: 2px;
  transition: width 0.5s ease;
}

.cm-fill.green { background: var(--accent-green); }
.cm-fill.blue { background: var(--accent-blue); }

.cm-value {
  font-size: 11px;
  color: var(--text-secondary);
  width: 55px;
  text-align: right;
}

.card-actions {
  display: flex;
  gap: 8px;
  margin-top: 4px;
  padding-top: 10px;
  border-top: 1px solid var(--border);
}

.empty-row {
  text-align: center;
  padding: 40px;
  color: var(--text-muted);
  font-size: 13px;
}

@media (max-width: 768px) {
  .container-row {
    grid-template-columns: 28px 36px 1fr 80px;
  }
  .row-image, .row-cpu, .row-mem, .row-state {
    display: none;
  }
  .group-actions {
    display: none;
  }
}
</style>

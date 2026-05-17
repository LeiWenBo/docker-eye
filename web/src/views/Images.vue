<template>
  <div class="images-page">
    <div class="page-header">
      <h2 class="page-title">镜像列表</h2>
      <span class="image-count">{{ store.images.length }} 个镜像</span>
    </div>

    <div class="table-container">
      <div class="table-header">
        <span class="col col-name">镜像名称</span>
        <span class="col col-tag">标签</span>
        <span class="col col-size sortable" @click="toggleSort">
          大小
          <svg v-if="sortAsc" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="12" height="12">
            <polyline points="18 15 12 9 6 15"/>
          </svg>
          <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" width="12" height="12">
            <polyline points="6 9 12 15 18 9"/>
          </svg>
        </span>
        <span class="col col-created">创建时间</span>
      </div>
      <div class="table-body">
        <div
          v-for="image in sortedImages"
          :key="image.id"
          class="table-row"
          :class="{ unused: isUnused(image) }"
        >
          <span class="col col-name">
            <span class="image-name">{{ image.name }}</span>
          </span>
          <span class="col col-tag">
            <span class="tag-badge">{{ image.tag || 'latest' }}</span>
          </span>
          <span class="col col-size">{{ formatSize(image.size) }}</span>
          <span class="col col-created">{{ formatDate(image.created) }}</span>
        </div>
        <div v-if="store.images.length === 0" class="empty-state">
          暂无镜像数据
        </div>
      </div>
    </div>

    <!-- Size summary -->
    <div class="size-summary" v-if="store.images.length > 0">
      <span class="summary-label">总占用空间:</span>
      <span class="summary-value">{{ formatSize(totalSize) }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useContainerStore } from '../stores/containers'

const store = useContainerStore()
const sortAsc = ref(false)

const sortedImages = computed(() => {
  const images = [...store.images]
  images.sort((a, b) => sortAsc.value ? a.size - b.size : b.size - a.size)
  return images
})

const totalSize = computed(() => {
  return store.images.reduce((sum, img) => sum + img.size, 0)
})

function toggleSort() {
  sortAsc.value = !sortAsc.value
}

function isUnused(image: { name: string; tag: string }): boolean {
  // Mark as potentially unused if tag is <none> or name contains <none>
  return image.name.includes('<none>') || image.tag === '<none>'
}

function formatSize(bytes: number): string {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i]
}

function formatDate(dateStr: string): string {
  if (!dateStr) return '-'
  try {
    const d = new Date(dateStr)
    const now = new Date()
    const diff = now.getTime() - d.getTime()
    const days = Math.floor(diff / (1000 * 60 * 60 * 24))

    if (days === 0) return '今天'
    if (days === 1) return '昨天'
    if (days < 7) return `${days} 天前`
    if (days < 30) return `${Math.floor(days / 7)} 周前`
    if (days < 365) return `${Math.floor(days / 30)} 个月前`
    return `${Math.floor(days / 365)} 年前`
  } catch {
    return dateStr
  }
}

onMounted(() => {
  store.fetchImages()
})
</script>

<style scoped>
.images-page {
  padding: 24px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.page-title {
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
}

.image-count {
  font-size: 12px;
  color: var(--text-muted);
  background: var(--bg-overlay);
  padding: 4px 10px;
  border-radius: 12px;
}

.table-container {
  background: var(--bg-overlay);
  border-radius: 12px;
  overflow: hidden;
}

.table-header {
  display: grid;
  grid-template-columns: 3fr 1fr 1fr 1.5fr;
  padding: 12px 20px;
  border-bottom: 1px solid var(--border);
  font-size: 11px;
  font-weight: 600;
  text-transform: uppercase;
  color: var(--text-muted);
  letter-spacing: 0.05em;
}

.sortable {
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 4px;
  user-select: none;
  transition: color 0.15s;
}

.sortable:hover {
  color: var(--text-primary);
}

.table-row {
  display: grid;
  grid-template-columns: 3fr 1fr 1fr 1.5fr;
  padding: 14px 20px;
  align-items: center;
  border-bottom: 1px solid rgba(69,71,90,0.3);
  transition: background 0.15s;
}

.table-row:last-child {
  border-bottom: none;
}

.table-row:hover {
  background: var(--bg-hover);
}

.table-row.unused {
  opacity: 0.6;
  background: rgba(243,139,168,0.03);
}

.table-row.unused::after {
  content: '未使用';
  position: absolute;
  right: 20px;
  font-size: 10px;
  color: var(--accent-yellow);
  background: rgba(249,226,175,0.1);
  padding: 2px 6px;
  border-radius: 3px;
}

.col {
  font-size: 13px;
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.image-name {
  color: var(--text-primary);
  font-weight: 500;
}

.tag-badge {
  font-size: 12px;
  color: var(--accent-blue);
  background: rgba(137,180,250,0.1);
  padding: 2px 8px;
  border-radius: 4px;
}

.empty-state {
  text-align: center;
  padding: 48px;
  color: var(--text-muted);
  font-size: 13px;
}

.size-summary {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 16px;
  background: var(--bg-overlay);
  border-radius: 8px;
  align-self: flex-end;
}

.summary-label {
  font-size: 12px;
  color: var(--text-muted);
}

.summary-value {
  font-size: 13px;
  font-weight: 600;
  color: var(--accent-peach);
}

@media (max-width: 768px) {
  .table-header, .table-row {
    grid-template-columns: 2fr 1fr 1fr;
  }
  .col-created {
    display: none;
  }
}
</style>

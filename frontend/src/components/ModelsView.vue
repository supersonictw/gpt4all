<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { Events } from '@wailsio/runtime'
import * as ModelService from '../../bindings/github.com/supersonictw/gpt4all-wails/modelservice'
import type { CatalogEntry, InstalledModel } from '../../bindings/github.com/supersonictw/gpt4all-wails/models/models'
import type { DownloadProgress } from '../../bindings/github.com/supersonictw/gpt4all-wails/models/models'

const emit = defineEmits<{ (e: 'use-model', path: string): void }>()

const installed = ref<InstalledModel[]>([])
const catalog = ref<CatalogEntry[]>([])
const catalogStatus = ref('')
const error = ref('')
const progress = ref<Record<string, { downloaded: number; total: number }>>({})
const downloadingName = ref('')

let offs: (() => void)[] = []

onMounted(async () => {
  offs = [
    Events.On('download-progress', (e) => {
      const p = (e as { data: DownloadProgress }).data
      if (!p) return
      progress.value[p.Name] = { downloaded: p.Downloaded, total: p.Total }
      downloadingName.value = p.Name
    }),
    Events.On('download-done', async () => {
      downloadingName.value = ''
      await refreshInstalled()
    }),
    Events.On('download-error', (e) => {
      downloadingName.value = ''
      error.value = (e as { data: string }).data ?? 'download failed'
    }),
  ]
  await refreshInstalled()
})

onUnmounted(() => {
  offs.forEach((off) => off())
})

async function refreshInstalled() {
  installed.value = (await ModelService.ListInstalled()) ?? []
}

async function fetchCatalog() {
  catalogStatus.value = 'loading...'
  error.value = ''
  try {
    catalog.value = (await ModelService.FetchCatalog()) ?? []
    catalogStatus.value = `${catalog.value.length} models`
  } catch (err) {
    catalogStatus.value = 'failed'
    error.value = String(err)
  }
}

async function download(entry: CatalogEntry) {
  error.value = ''
  progress.value[entry.filename] = { downloaded: 0, total: 0 }
  try {
    await ModelService.DownloadModel(entry)
  } catch (err) {
    error.value = String(err)
  }
}

async function remove(name: string) {
  error.value = ''
  try {
    await ModelService.DeleteModel(name)
    await refreshInstalled()
  } catch (err) {
    error.value = String(err)
  }
}

function formatBytes(n: number): string {
  if (!n) return '—'
  const units = ['B', 'KB', 'MB', 'GB']
  let i = 0
  let v = n
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024
    i++
  }
  return `${v.toFixed(v >= 100 || i === 0 ? 0 : 1)} ${units[i]}`
}

function progressPct(name: string): number {
  const p = progress.value[name]
  if (!p || !p.total) return 0
  return Math.min(100, Math.round((p.downloaded / p.total) * 100))
}
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto p-4">
    <p v-if="error" class="text-xs text-destructive">{{ error }}</p>

    <!-- Installed -->
    <section>
      <h2 class="mb-2 text-sm font-semibold">Installed models</h2>
      <div v-if="installed.length === 0" class="text-xs text-muted-foreground">
        No models installed. Download one from the catalog below.
      </div>
      <div
        v-for="m in installed"
        :key="m.Path"
        class="mb-1 flex items-center justify-between rounded-md border bg-card px-3 py-2 text-sm"
      >
        <div class="min-w-0">
          <div class="truncate">{{ m.Name }}</div>
          <div class="text-xs text-muted-foreground">{{ formatBytes(m.Size) }}</div>
        </div>
        <div class="flex shrink-0 gap-2">
          <button
            type="button"
            class="rounded-md bg-primary px-3 py-1 text-xs text-primary-foreground hover:opacity-90"
            @click="emit('use-model', m.Path)"
          >
            Use
          </button>
          <button
            type="button"
            class="rounded-md border px-3 py-1 text-xs text-muted-foreground hover:text-destructive"
            @click="remove(m.Name)"
          >
            Delete
          </button>
        </div>
      </div>
    </section>

    <!-- Catalog -->
    <section>
      <div class="mb-2 flex items-center justify-between">
        <h2 class="text-sm font-semibold">Model catalog</h2>
        <div class="flex items-center gap-2">
          <span class="text-xs text-muted-foreground">{{ catalogStatus }}</span>
          <button
            type="button"
            class="rounded-md border px-3 py-1 text-xs hover:bg-accent"
            @click="fetchCatalog"
          >
            Refresh catalog
          </button>
        </div>
      </div>
      <div
        v-for="entry in catalog"
        :key="entry.filename"
        class="mb-1 rounded-md border bg-card px-3 py-2 text-sm"
      >
        <div class="flex items-center justify-between gap-2">
          <div class="min-w-0">
            <div class="truncate">
              {{ entry.name }}
              <span class="text-xs text-muted-foreground">
                {{ entry.parameters }} · {{ entry.quant }} · {{ formatBytes(Number(entry.filesize)) }}
              </span>
            </div>
            <div class="truncate text-xs text-muted-foreground">{{ entry.description }}</div>
          </div>
          <button
            type="button"
            class="shrink-0 rounded-md bg-primary px-3 py-1 text-xs text-primary-foreground hover:opacity-90 disabled:opacity-50"
            :disabled="downloadingName !== ''"
            @click="download(entry)"
          >
            Download
          </button>
        </div>
        <div v-if="progress[entry.filename]" class="mt-1 h-1.5 w-full rounded-full bg-secondary">
          <div
            class="h-1.5 rounded-full bg-primary transition-all"
            :style="{ width: progressPct(entry.filename) + '%' }"
          ></div>
        </div>
      </div>
    </section>
  </div>
</template>

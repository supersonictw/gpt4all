<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { Events } from '@wailsio/runtime'
import * as ModelService from '../../bindings/github.com/supersonictw/gpt4all-chat/modelservice'
import type { CatalogEntry, InstalledModel } from '../../bindings/github.com/supersonictw/gpt4all-chat/models/models'
import type { DownloadProgress } from '../../bindings/github.com/supersonictw/gpt4all-chat/models/models'
import { useI18n } from '../i18n'
import AppIcon from './AppIcon.vue'
import PageShell from './PageShell.vue'

const emit = defineEmits<{ (e: 'use-model', path: string): void }>()
const { t } = useI18n()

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
      error.value = (e as { data: string }).data ?? t('models.failed')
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
  catalogStatus.value = t('models.loading')
  error.value = ''
  try {
    catalog.value = (await ModelService.FetchCatalog()) ?? []
    catalogStatus.value = `${catalog.value.length} ${t('models.count')}`
  } catch (err) {
    catalogStatus.value = t('models.failed')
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
  <PageShell :title="t('tabs.models')" :description="t('models.subtitle')">
    <div class="flex flex-col gap-6">
      <p
        v-if="error"
        role="alert"
        class="rounded-lg border bg-card px-3 py-2 text-sm text-destructive"
      >
        {{ error }}
      </p>

      <section aria-labelledby="installed-models-heading">
        <h2 id="installed-models-heading" class="mb-2 text-sm font-semibold text-foreground">
          {{ t('models.installed') }}
        </h2>
        <div class="overflow-hidden rounded-xl border bg-card">
          <p v-if="installed.length === 0" class="px-4 py-6 text-sm text-muted-foreground">
            {{ t('models.noInstalled') }}
          </p>
          <div v-else class="divide-y divide-border">
            <div
              v-for="m in installed"
              :key="m.Path"
              class="flex flex-col gap-3 px-4 py-3 sm:flex-row sm:items-center sm:justify-between"
            >
              <div class="min-w-0">
                <div class="break-words text-sm font-medium text-foreground">{{ m.Name }}</div>
                <div class="mt-1 text-xs tabular-nums text-muted-foreground">
                  {{ formatBytes(m.Size) }}
                </div>
              </div>
              <div class="flex shrink-0 flex-wrap gap-2">
                <button
                  type="button"
                  class="inline-flex items-center justify-center rounded-lg bg-primary px-3 py-2 text-sm font-medium text-primary-foreground transition-colors duration-150 hover:bg-primary/90"
                  :aria-label="`${t('models.useModel')}: ${m.Name}`"
                  @click="emit('use-model', m.Path)"
                >
                  {{ t('models.use') }}
                </button>
                <button
                  type="button"
                  class="inline-flex items-center justify-center rounded-lg border bg-card px-3 py-2 text-sm font-medium text-destructive transition-colors duration-150 hover:bg-accent"
                  :aria-label="`${t('models.deleteModel')}: ${m.Name}`"
                  @click="remove(m.Name)"
                >
                  {{ t('models.delete') }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </section>

      <section aria-labelledby="model-catalog-heading">
        <div class="mb-2 flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <h2 id="model-catalog-heading" class="text-sm font-semibold text-foreground">
            {{ t('models.catalog') }}
          </h2>
          <div class="flex flex-wrap items-center gap-2">
            <span v-if="catalogStatus" role="status" class="text-xs text-muted-foreground">
              {{ catalogStatus }}
            </span>
            <button
              type="button"
              class="inline-flex items-center justify-center gap-2 rounded-lg border bg-card px-3 py-2 text-sm font-medium transition-colors duration-150 hover:bg-accent"
              @click="fetchCatalog"
            >
              <AppIcon name="refresh" :size="16" />
              {{ catalogStatus === '' ? t('models.loadCatalog') : t('models.refresh') }}
            </button>
          </div>
        </div>

        <div class="overflow-hidden rounded-xl border bg-card">
          <p v-if="catalog.length === 0" class="px-4 py-6 text-sm text-muted-foreground">
            {{ t('models.emptyCatalog') }}
          </p>
          <div v-else class="divide-y divide-border">
            <div v-for="entry in catalog" :key="entry.filename" class="px-4 py-4">
              <div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
                <div class="min-w-0">
                  <div class="break-words text-sm font-medium text-foreground">
                    {{ entry.name }}
                  </div>
                  <div class="mt-2 flex flex-wrap items-center gap-2 text-xs tabular-nums text-secondary-foreground">
                    <span class="rounded-full bg-secondary px-2 py-0.5">{{ entry.parameters }}</span>
                    <span class="rounded-full bg-secondary px-2 py-0.5">{{ entry.quant }}</span>
                    <span class="rounded-full bg-secondary px-2 py-0.5">{{ formatBytes(Number(entry.filesize)) }}</span>
                  </div>
                  <p class="mt-2 text-sm leading-6 text-muted-foreground">
                    {{ entry.description }}
                  </p>
                </div>
                <button
                  type="button"
                  class="inline-flex shrink-0 items-center justify-center self-start rounded-lg bg-primary px-3 py-2 text-sm font-medium text-primary-foreground transition-colors duration-150 hover:bg-primary/90 disabled:cursor-not-allowed disabled:opacity-50 sm:self-auto"
                  :disabled="downloadingName !== ''"
                  :aria-label="`${t('models.downloadModel')}: ${entry.name}`"
                  @click="download(entry)"
                >
                  {{ t('models.download') }}
                </button>
              </div>
              <div v-if="progress[entry.filename]" class="mt-3 flex items-center gap-3">
                <div
                  class="h-1.5 flex-1 overflow-hidden rounded-full bg-secondary"
                  role="progressbar"
                  :aria-label="`${t('models.downloadModel')}: ${entry.name}`"
                  aria-valuemin="0"
                  aria-valuemax="100"
                  :aria-valuenow="progressPct(entry.filename)"
                >
                  <div
                    class="h-full rounded-full bg-primary"
                    :style="{ width: `${progressPct(entry.filename)}%` }"
                  ></div>
                </div>
                <span class="w-10 text-right text-xs tabular-nums text-muted-foreground">
                  {{ progressPct(entry.filename) }}%
                </span>
              </div>
            </div>
          </div>
        </div>
      </section>
    </div>
  </PageShell>
</template>

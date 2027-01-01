<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { Events } from '@wailsio/runtime'
import * as LocalDocsService from '../../bindings/github.com/supersonictw/gpt4all-chat/localdocsservice'
import type { Collection, Document } from '../../bindings/github.com/supersonictw/gpt4all-chat/store/models'
import type { IndexProgress } from '../../bindings/github.com/supersonictw/gpt4all-chat/models'
import AppIcon from './AppIcon.vue'
import PageShell from './PageShell.vue'
import { useI18n } from '../i18n'

const { t } = useI18n()

const collections = ref<Collection[]>([])
const activeCollectionID = ref<number | null>(null)
const documents = ref<Document[]>([])

const newCollectionName = ref('')
const docPath = ref('')
const embedPath = ref('')
const embedStatus = ref(t('docs.noEmbed'))
const indexStatus = ref('')
const error = ref('')

let offs: (() => void)[] = []

onMounted(async () => {
  offs = [
    Events.On('index-progress', (e) => {
      const p = (e as { data: IndexProgress }).data
      if (p) indexStatus.value = `${t('docs.indexing')} ${p.Document}: ${p.Current}/${p.Total} ${t('docs.chunks')}`
    }),
    Events.On('index-done', async () => {
      indexStatus.value = ''
      await loadDocuments()
    }),
    Events.On('index-error', (e) => {
      indexStatus.value = ''
      error.value = (e as { data: string }).data ?? t('docs.indexFailed')
    }),
  ]
  await refreshCollections()
})

onUnmounted(() => {
  offs.forEach((off) => off())
})

async function refreshCollections() {
  collections.value = (await LocalDocsService.ListCollections()) ?? []
  if (activeCollectionID.value === null && collections.value.length > 0) {
    await selectCollection(collections.value[0].ID)
  }
}

async function selectCollection(id: number) {
  activeCollectionID.value = id
  await loadDocuments()
}

async function loadDocuments() {
  if (activeCollectionID.value === null) {
    documents.value = []
    return
  }
  documents.value = (await LocalDocsService.ListDocuments(activeCollectionID.value)) ?? []
}

async function createCollection() {
  const name = newCollectionName.value.trim()
  if (!name) return
  error.value = ''
  try {
    const c = await LocalDocsService.CreateCollection(name)
    newCollectionName.value = ''
    activeCollectionID.value = c.ID
    documents.value = []
    await refreshCollections()
  } catch (err) {
    error.value = String(err)
  }
}

async function deleteCollection(id: number) {
  error.value = ''
  try {
    await LocalDocsService.DeleteCollection(id)
    if (activeCollectionID.value === id) {
      activeCollectionID.value = null
      documents.value = []
    }
    await refreshCollections()
  } catch (err) {
    error.value = String(err)
  }
}

async function loadEmbeddingModel() {
  embedStatus.value = t('common.loading')
  error.value = ''
  try {
    await LocalDocsService.LoadEmbeddingModel(embedPath.value)
    embedStatus.value = t('docs.embedLoaded')
  } catch (err) {
    embedStatus.value = t('docs.loadFailed')
    error.value = String(err)
  }
}

async function addDocument() {
  if (activeCollectionID.value === null || !docPath.value.trim()) return
  error.value = ''
  try {
    await LocalDocsService.AddDocument(activeCollectionID.value, docPath.value.trim())
    docPath.value = ''
  } catch (err) {
    error.value = String(err)
  }
}
</script>

<template>
  <PageShell :title="t('tabs.docs')" :description="t('docs.subtitle')">
    <div class="grid grid-cols-1 gap-5 lg:grid-cols-[240px_minmax(0,1fr)]">
      <aside class="min-w-0 rounded-xl border bg-card p-3" aria-labelledby="docs-collections-heading">
        <div class="mb-3 flex items-center gap-2">
          <AppIcon name="folder" :size="18" class="text-primary" />
          <h3 id="docs-collections-heading" class="text-sm font-semibold text-foreground">
            {{ t('docs.collections') }}
          </h3>
        </div>

        <div class="mb-4">
          <label for="docs-new-collection" class="mb-2 block text-xs font-medium text-foreground">
            {{ t('docs.collectionName') }}
          </label>
          <input
            id="docs-new-collection"
            v-model="newCollectionName"
            type="text"
            :placeholder="t('docs.newCollection')"
            class="h-10 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
            @keydown.enter.exact.prevent="createCollection"
          />
          <button
            type="button"
            class="mt-2 inline-flex w-full items-center justify-center gap-2 rounded-lg bg-primary px-3 py-2 text-sm font-medium text-primary-foreground transition-colors duration-150 hover:bg-primary/90"
            @click="createCollection"
          >
            <AppIcon name="plus" :size="16" />
            {{ t('docs.createCollection') }}
          </button>
        </div>

        <div class="divide-y divide-border">
          <div
            v-for="c in collections"
            :key="c.ID"
            class="flex items-center justify-between gap-1"
            :class="c.ID === activeCollectionID ? 'bg-accent text-accent-foreground' : 'text-foreground hover:bg-accent/50'"
          >
            <button
              type="button"
              class="min-w-0 flex-1 px-2 py-2 text-left text-sm"
              :aria-pressed="c.ID === activeCollectionID"
              @click.stop="selectCollection(c.ID)"
            >
              <span class="block truncate">{{ c.Name }}</span>
            </button>
            <button
              type="button"
              class="mr-1 inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-muted-foreground transition-colors duration-150 hover:bg-accent hover:text-destructive"
              :aria-label="t('docs.deleteCollection')"
              :title="t('docs.deleteCollection')"
              @click.stop="deleteCollection(c.ID)"
            >
              <AppIcon name="trash" :size="16" />
            </button>
          </div>
          <p v-if="collections.length === 0" class="px-2 py-3 text-xs text-muted-foreground">
            {{ t('docs.noCollections') }}
          </p>
        </div>
      </aside>

      <main class="flex min-w-0 flex-col gap-5">
        <section class="rounded-xl border bg-card p-4" aria-labelledby="docs-embedding-label">
          <label id="docs-embedding-label" for="docs-embedding-path" class="mb-2 block text-sm font-medium text-foreground">
            {{ t('docs.embeddingModel') }}
          </label>
          <div class="flex flex-col gap-2 sm:flex-row">
            <input
              id="docs-embedding-path"
              v-model="embedPath"
              type="text"
              :placeholder="t('docs.embedPlaceholder')"
              class="h-10 w-full min-w-0 rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20 sm:flex-1"
            />
            <button
              type="button"
              class="inline-flex h-10 shrink-0 items-center justify-center rounded-lg bg-primary px-3 py-2 text-sm font-medium text-primary-foreground transition-colors duration-150 hover:bg-primary/90"
              @click="loadEmbeddingModel"
            >
              {{ t('docs.loadEmbedding') }}
            </button>
          </div>
          <p role="status" class="mt-2 text-xs text-muted-foreground">{{ embedStatus }}</p>
        </section>

        <section class="rounded-xl border bg-card p-4" aria-labelledby="docs-document-path-label">
          <label id="docs-document-path-label" for="docs-document-path" class="mb-2 block text-sm font-medium text-foreground">
            {{ t('docs.documentPath') }}
          </label>
          <div class="flex flex-col gap-2 sm:flex-row">
            <input
              id="docs-document-path"
              v-model="docPath"
              type="text"
              :placeholder="t('docs.docPlaceholder')"
              class="h-10 w-full min-w-0 rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20 disabled:cursor-not-allowed disabled:opacity-50 sm:flex-1"
              :disabled="activeCollectionID === null"
              @keydown.enter.exact.prevent="addDocument"
            />
            <button
              type="button"
              class="inline-flex h-10 shrink-0 items-center justify-center rounded-lg bg-primary px-3 py-2 text-sm font-medium text-primary-foreground transition-colors duration-150 hover:bg-primary/90 disabled:cursor-not-allowed disabled:opacity-50"
              :disabled="activeCollectionID === null || !docPath.trim()"
              @click="addDocument"
            >
              {{ t('docs.addDocument') }}
            </button>
          </div>
          <p class="mt-2 text-xs leading-5 text-muted-foreground">{{ t('docs.documentsHint') }}</p>
        </section>

        <p v-if="indexStatus" role="status" class="text-sm text-primary">{{ indexStatus }}</p>
        <p v-if="error" role="alert" class="text-sm text-destructive">{{ error }}</p>

        <section class="overflow-hidden rounded-xl border bg-card" aria-labelledby="docs-documents-heading">
          <div class="border-b border-border px-4 py-3">
            <h3 id="docs-documents-heading" class="text-sm font-semibold text-foreground">
              {{ t('docs.documents') }}
            </h3>
          </div>
          <div class="divide-y divide-border">
            <p v-if="documents.length === 0" class="px-4 py-4 text-sm text-muted-foreground">
              {{ activeCollectionID === null ? t('docs.selectCollection') : t('docs.noDocuments') }}
            </p>
            <div v-for="d in documents" :key="d.ID" class="px-4 py-3">
              <div class="truncate text-sm text-foreground">{{ d.Name }}</div>
              <div class="mt-1 truncate text-xs text-muted-foreground">{{ d.SourcePath }}</div>
            </div>
          </div>
        </section>
      </main>
    </div>
  </PageShell>
</template>

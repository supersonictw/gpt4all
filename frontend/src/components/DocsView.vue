<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { Events } from '@wailsio/runtime'
import * as LocalDocsService from '../../bindings/github.com/supersonictw/gpt4all-wails/localdocsservice'
import type { Collection, Document } from '../../bindings/github.com/supersonictw/gpt4all-wails/store/models'
import type { IndexProgress } from '../../bindings/github.com/supersonictw/gpt4all-wails/models'

const collections = ref<Collection[]>([])
const activeCollectionID = ref<number | null>(null)
const documents = ref<Document[]>([])

const newCollectionName = ref('')
const docPath = ref('')
const embedPath = ref('')
const embedStatus = ref('no embedding model loaded')
const indexStatus = ref('')
const error = ref('')

let offs: (() => void)[] = []

onMounted(async () => {
  offs = [
    Events.On('index-progress', (e) => {
      const p = (e as { data: IndexProgress }).data
      if (p) indexStatus.value = `Indexing ${p.Document}: ${p.Current}/${p.Total} chunks`
    }),
    Events.On('index-done', async () => {
      indexStatus.value = ''
      await loadDocuments()
    }),
    Events.On('index-error', (e) => {
      indexStatus.value = ''
      error.value = (e as { data: string }).data ?? 'indexing failed'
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
  embedStatus.value = 'loading...'
  error.value = ''
  try {
    await LocalDocsService.LoadEmbeddingModel(embedPath.value)
    embedStatus.value = 'embedding model loaded'
  } catch (err) {
    embedStatus.value = 'load failed'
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
  <div class="flex min-h-0 flex-1 gap-4 overflow-hidden p-4">
    <!-- Collections sidebar -->
    <aside class="flex w-56 shrink-0 flex-col gap-2">
      <h2 class="text-sm font-semibold">Collections</h2>
      <div class="flex gap-1">
        <input
          v-model="newCollectionName"
          type="text"
          placeholder="New collection"
          class="h-8 min-w-0 flex-1 rounded-md border bg-card px-2 text-xs outline-none focus:ring-2 focus:ring-ring"
          @keydown.enter.exact.prevent="createCollection"
        />
        <button
          type="button"
          class="h-8 rounded-md bg-primary px-2 text-xs text-primary-foreground hover:opacity-90"
          @click="createCollection"
        >
          +
        </button>
      </div>
      <div class="min-h-0 flex-1 overflow-y-auto">
        <div
          v-for="c in collections"
          :key="c.ID"
          class="group mb-1 flex cursor-pointer items-center justify-between rounded-md px-2 py-1.5 text-sm"
          :class="c.ID === activeCollectionID ? 'bg-accent text-accent-foreground' : 'hover:bg-accent/50'"
          @click="selectCollection(c.ID)"
        >
          <span class="truncate">{{ c.Name }}</span>
          <button
            type="button"
            class="ml-1 hidden shrink-0 text-muted-foreground hover:text-destructive group-hover:block"
            @click.stop="deleteCollection(c.ID)"
          >
            ×
          </button>
        </div>
        <p v-if="collections.length === 0" class="px-2 py-1 text-xs text-muted-foreground">No collections yet</p>
      </div>
    </aside>

    <!-- Documents -->
    <main class="flex min-w-0 flex-1 flex-col gap-3">
      <section class="flex items-center gap-2">
        <input
          v-model="embedPath"
          type="text"
          placeholder="/path/to/embedding-model.gguf"
          class="h-8 flex-1 rounded-md border bg-card px-3 text-xs outline-none focus:ring-2 focus:ring-ring"
        />
        <button
          type="button"
          class="h-8 rounded-md bg-primary px-3 text-xs text-primary-foreground hover:opacity-90"
          @click="loadEmbeddingModel"
        >
          Load embedding model
        </button>
        <span class="text-xs text-muted-foreground">{{ embedStatus }}</span>
      </section>

      <section class="flex items-center gap-2">
        <input
          v-model="docPath"
          type="text"
          placeholder="/path/to/document.(txt|md|docx|pdf)"
          class="h-8 flex-1 rounded-md border bg-card px-3 text-xs outline-none focus:ring-2 focus:ring-ring"
          :disabled="activeCollectionID === null"
          @keydown.enter.exact.prevent="addDocument"
        />
        <button
          type="button"
          class="h-8 rounded-md bg-primary px-3 text-xs text-primary-foreground hover:opacity-90 disabled:opacity-50"
          :disabled="activeCollectionID === null || !docPath.trim()"
          @click="addDocument"
        >
          Add document
        </button>
      </section>

      <p v-if="indexStatus" class="text-xs text-primary">{{ indexStatus }}</p>
      <p v-if="error" class="text-xs text-destructive">{{ error }}</p>

      <section class="min-h-0 flex-1 overflow-y-auto rounded-md border bg-card p-3">
        <h3 class="mb-2 text-xs font-semibold text-muted-foreground">Documents</h3>
        <div v-if="documents.length === 0" class="text-xs text-muted-foreground">
          {{ activeCollectionID === null ? 'Select a collection.' : 'No documents indexed yet.' }}
        </div>
        <div v-for="d in documents" :key="d.ID" class="border-b py-1.5 text-sm last:border-0">
          <div class="truncate">{{ d.Name }}</div>
          <div class="truncate text-xs text-muted-foreground">{{ d.SourcePath }}</div>
        </div>
      </section>
    </main>
  </div>
</template>

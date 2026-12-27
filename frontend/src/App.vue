<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { Events } from '@wailsio/runtime'
import { useTheme, type Theme } from './composables/useTheme'
import * as InferenceService from '../bindings/github.com/supersonictw/gpt4all-wails/inferenceservice'

const { theme, setTheme, initTheme } = useTheme()

const modelPath = ref('')
const status = ref('no model loaded')
const prompt = ref('Question: What is the capital of France?\nAnswer:')
const output = ref('')
const generating = ref(false)

let offs: (() => void)[] = []

onMounted(() => {
  initTheme()
  offs = [
    Events.On('inference-token', (e) => {
      output.value += (e as { data: string }).data ?? ''
    }),
    Events.On('inference-done', () => {
      generating.value = false
      status.value = 'done'
    }),
    Events.On('inference-error', (e) => {
      generating.value = false
      status.value = 'error: ' + ((e as { data: string }).data ?? 'unknown')
    }),
  ]
})

onUnmounted(() => {
  offs.forEach((off) => off())
})

async function loadModel() {
  status.value = 'loading...'
  try {
    await InferenceService.LoadModel(modelPath.value)
    status.value = 'model loaded'
  } catch (err) {
    status.value = 'load failed: ' + String(err)
  }
}

async function generate() {
  if (generating.value) return
  output.value = ''
  generating.value = true
  status.value = 'generating...'
  try {
    await InferenceService.Generate(prompt.value, 128)
  } catch (err) {
    generating.value = false
    status.value = 'error: ' + String(err)
  }
}

const options: { value: Theme; label: string }[] = [
  { value: 'light', label: 'Light' },
  { value: 'dark', label: 'Dark' },
  { value: 'system', label: 'System' },
]
</script>

<template>
  <div class="flex h-full flex-col bg-background text-foreground">
    <header class="flex items-center justify-between border-b px-6 py-3">
      <h1 class="text-lg font-semibold">GPT4All Wails</h1>
      <div class="flex gap-1 rounded-lg border bg-card p-1">
        <button
          v-for="option in options"
          :key="option.value"
          type="button"
          class="rounded-md px-3 py-1 text-sm transition-colors"
          :class="
            theme === option.value
              ? 'bg-primary text-primary-foreground'
              : 'text-muted-foreground hover:bg-accent hover:text-accent-foreground'
          "
          @click="setTheme(option.value)"
        >
          {{ option.label }}
        </button>
      </div>
    </header>

    <main class="flex flex-1 flex-col gap-4 overflow-hidden p-6">
      <section class="flex items-center gap-2">
        <input
          v-model="modelPath"
          type="text"
          placeholder="/path/to/model.gguf"
          class="h-9 flex-1 rounded-md border bg-card px-3 text-sm outline-none focus:ring-2 focus:ring-ring"
        />
        <button
          type="button"
          class="h-9 rounded-md bg-primary px-4 text-sm text-primary-foreground hover:opacity-90"
          @click="loadModel"
        >
          Load model
        </button>
        <span class="text-sm text-muted-foreground">{{ status }}</span>
      </section>

      <section class="min-h-0 flex-1 overflow-y-auto rounded-md border bg-card p-4">
        <pre class="whitespace-pre-wrap text-sm">{{ output || '— output appears here —' }}</pre>
      </section>

      <section class="flex flex-col gap-2">
        <textarea
          v-model="prompt"
          rows="3"
          class="w-full rounded-md border bg-card p-3 text-sm outline-none focus:ring-2 focus:ring-ring"
        ></textarea>
        <button
          type="button"
          class="h-9 self-end rounded-md bg-primary px-4 text-sm text-primary-foreground hover:opacity-90 disabled:opacity-50"
          :disabled="generating"
          @click="generate"
        >
          {{ generating ? 'Generating…' : 'Generate' }}
        </button>
      </section>
    </main>
  </div>
</template>

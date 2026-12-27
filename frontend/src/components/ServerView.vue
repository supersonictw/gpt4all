<script setup lang="ts">
import { onMounted, ref } from 'vue'
import * as ServerService from '../../bindings/github.com/supersonictw/gpt4all-wails/serverservice'

const port = ref(8080)
const status = ref('stopped')
const error = ref('')

onMounted(async () => {
  status.value = await ServerService.Status()
})

async function start() {
  error.value = ''
  try {
    await ServerService.Start(port.value)
    status.value = await ServerService.Status()
  } catch (err) {
    error.value = String(err)
  }
}

async function stop() {
  error.value = ''
  try {
    await ServerService.Stop()
    status.value = await ServerService.Status()
  } catch (err) {
    error.value = String(err)
  }
}

async function refresh() {
  status.value = await ServerService.Status()
}
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto p-4">
    <h2 class="text-sm font-semibold">OpenAI-compatible server</h2>

    <section class="flex items-center gap-2">
      <label class="text-xs text-muted-foreground">Port</label>
      <input
        v-model.number="port"
        type="number"
        min="1"
        max="65535"
        class="h-8 w-24 rounded-md border bg-card px-2 text-xs outline-none focus:ring-2 focus:ring-ring"
        :disabled="status !== 'stopped'"
      />
      <button
        v-if="status === 'stopped'"
        type="button"
        class="h-8 rounded-md bg-primary px-3 text-xs text-primary-foreground hover:opacity-90"
        @click="start"
      >
        Start server
      </button>
      <button
        v-else
        type="button"
        class="h-8 rounded-md border px-3 text-xs hover:bg-accent"
        @click="stop"
      >
        Stop server
      </button>
      <button type="button" class="h-8 rounded-md border px-3 text-xs hover:bg-accent" @click="refresh">
        Refresh
      </button>
      <span class="text-xs" :class="status === 'stopped' ? 'text-muted-foreground' : 'text-primary'">{{ status }}</span>
    </section>

    <p v-if="error" class="text-xs text-destructive">{{ error }}</p>

    <section class="rounded-md border bg-card p-4 text-xs">
      <h3 class="mb-2 font-semibold">Endpoints (binds to 127.0.0.1 only)</h3>
      <pre class="whitespace-pre-wrap text-muted-foreground">GET  http://127.0.0.1:{{ port }}/v1/models
POST http://127.0.0.1:{{ port }}/v1/chat/completions
POST http://127.0.0.1:{{ port }}/v1/completions

Example:
curl http://127.0.0.1:{{ port }}/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{"model":"local","messages":[{"role":"user","content":"Hello"}]}'</pre>
      <p class="mt-2 text-muted-foreground">
        The server uses the chat model currently loaded in the Chat view. Load a model there first.
      </p>
    </section>
  </div>
</template>

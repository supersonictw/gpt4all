<script setup lang="ts">
import { onMounted, ref } from 'vue'
import * as ServerService from '../../bindings/github.com/supersonictw/gpt4all-chat/serverservice'
import { useI18n } from '../i18n'
import AppIcon from './AppIcon.vue'
import PageShell from './PageShell.vue'

const { t } = useI18n()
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
  <PageShell :title="t('server.title')" :description="t('server.subtitle')">
    <template #actions>
      <span
        role="status"
        class="inline-flex items-center gap-2 rounded-full border border-border bg-card px-3 py-1 text-xs font-medium text-foreground"
      >
        <span
          class="h-2 w-2 rounded-full"
          :class="status === 'stopped' ? 'bg-muted-foreground' : 'bg-primary'"
          aria-hidden="true"
        ></span>
        {{ status === 'stopped' ? t('server.stopped') : t('server.running') }}
      </span>
    </template>

    <div class="flex flex-col gap-4">
      <section class="rounded-xl border border-border bg-card p-4">
        <div class="flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-end">
          <div class="flex w-full flex-col gap-1.5 sm:w-auto">
            <label for="server-port" class="text-sm font-medium text-foreground">
              {{ t('server.port') }}
            </label>
            <input
              id="server-port"
              v-model.number="port"
              type="number"
              min="1"
              max="65535"
              class="h-10 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20 disabled:cursor-not-allowed disabled:opacity-50 sm:w-32"
              :disabled="status !== 'stopped'"
            />
          </div>

          <div class="flex flex-wrap gap-2 sm:ml-auto">
            <button
              v-if="status === 'stopped'"
              type="button"
              class="inline-flex h-10 items-center justify-center gap-2 rounded-lg bg-primary px-3 py-2 text-sm font-medium text-primary-foreground transition-colors duration-150 hover:bg-primary/90"
              @click="start"
            >
              <AppIcon name="server" :size="16" />
              {{ t('server.start') }}
            </button>
            <button
              v-else
              type="button"
              class="inline-flex h-10 items-center justify-center gap-2 rounded-lg border border-border bg-card px-3 py-2 text-sm font-medium text-foreground transition-colors duration-150 hover:bg-accent"
              @click="stop"
            >
              <AppIcon name="x" :size="16" />
              {{ t('server.stop') }}
            </button>
            <button
              type="button"
              class="inline-flex h-10 items-center justify-center gap-2 rounded-lg border border-border bg-card px-3 py-2 text-sm font-medium text-foreground transition-colors duration-150 hover:bg-accent"
              @click="refresh"
            >
              <AppIcon name="refresh" :size="16" />
              {{ t('server.refresh') }}
            </button>
          </div>
        </div>

        <p v-if="error" role="alert" class="mt-3 text-sm text-destructive">{{ error }}</p>
      </section>

      <section class="overflow-hidden rounded-xl border border-border bg-card" aria-labelledby="server-endpoints-title">
        <header class="flex flex-wrap items-center justify-between gap-2 border-b border-border px-4 py-3">
          <h3 id="server-endpoints-title" class="text-sm font-semibold text-foreground">
            {{ t('server.endpoints') }}
          </h3>
          <span
            class="inline-flex shrink-0 items-center rounded-full border border-border bg-secondary px-2.5 py-1 text-xs font-medium text-secondary-foreground"
          >
            {{ t('server.localOnly') }}
          </span>
        </header>

        <pre class="overflow-x-auto bg-secondary p-4 font-mono text-xs leading-6 text-secondary-foreground">GET  http://127.0.0.1:{{ port }}/v1/models
POST http://127.0.0.1:{{ port }}/v1/chat/completions
POST http://127.0.0.1:{{ port }}/v1/completions

curl http://127.0.0.1:{{ port }}/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{"model":"local","messages":[{"role":"user","content":"Hello"}]}'</pre>

        <footer class="border-t border-border px-4 py-3 text-sm leading-6 text-muted-foreground">
          {{ t('server.hint') }}
        </footer>
      </section>
    </div>
  </PageShell>
</template>

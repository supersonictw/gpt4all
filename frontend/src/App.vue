<script setup lang="ts">
import { onMounted } from 'vue'
import { useTheme, type Theme } from './composables/useTheme'

const { theme, setTheme, initTheme } = useTheme()

onMounted(() => {
  initTheme()
})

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
    <main class="flex flex-1 items-center justify-center p-6">
      <p class="text-muted-foreground">
        Wails 3 skeleton ready — Phase 0 (cgo inference bridge) coming next.
      </p>
    </main>
  </div>
</template>

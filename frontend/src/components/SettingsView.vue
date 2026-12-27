<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import * as SettingsService from '../../bindings/github.com/supersonictw/gpt4all-wails/settingsservice'
import { useI18n, type Locale } from '../i18n'
import { useTheme, type Theme } from '../composables/useTheme'

const { t, locale, setLocale } = useI18n()
const { theme, setTheme } = useTheme()

interface Settings {
  chatModelPath: string
  embeddingModelPath: string
  serverPort: number
  maxTokens: number
}

const form = reactive<Settings>({
  chatModelPath: '',
  embeddingModelPath: '',
  serverPort: 8080,
  maxTokens: 256,
})
const saved = ref(false)
const error = ref('')

onMounted(async () => {
  try {
    const s = await SettingsService.GetSettings()
    form.chatModelPath = s.chatModelPath
    form.embeddingModelPath = s.embeddingModelPath
    form.serverPort = s.serverPort
    form.maxTokens = s.maxTokens
  } catch (err) {
    error.value = String(err)
  }
})

async function save() {
  saved.value = false
  error.value = ''
  try {
    await SettingsService.SaveSettings({ ...form })
    saved.value = true
  } catch (err) {
    error.value = String(err)
  }
}

const locales: { value: Locale; label: string }[] = [
  { value: 'en', label: 'English' },
  { value: 'zh-TW', label: '繁體中文' },
]
const themes: { value: Theme; labelKey: string }[] = [
  { value: 'light', labelKey: 'theme.light' },
  { value: 'dark', labelKey: 'theme.dark' },
  { value: 'system', labelKey: 'theme.system' },
]
</script>

<template>
  <div class="min-h-0 flex-1 overflow-y-auto p-4">
    <h2 class="mb-4 text-sm font-semibold">{{ t('settings.title') }}</h2>

    <div class="max-w-lg space-y-4">
      <label class="block">
        <span class="mb-1 block text-xs text-muted-foreground">{{ t('settings.chatModel') }}</span>
        <input
          v-model="form.chatModelPath"
          type="text"
          class="h-9 w-full rounded-md border bg-card px-3 text-sm outline-none focus:ring-2 focus:ring-ring"
        />
      </label>

      <label class="block">
        <span class="mb-1 block text-xs text-muted-foreground">{{ t('settings.embeddingModel') }}</span>
        <input
          v-model="form.embeddingModelPath"
          type="text"
          class="h-9 w-full rounded-md border bg-card px-3 text-sm outline-none focus:ring-2 focus:ring-ring"
        />
      </label>

      <div class="flex gap-4">
        <label class="block flex-1">
          <span class="mb-1 block text-xs text-muted-foreground">{{ t('settings.serverPort') }}</span>
          <input
            v-model.number="form.serverPort"
            type="number"
            min="1"
            max="65535"
            class="h-9 w-full rounded-md border bg-card px-3 text-sm outline-none focus:ring-2 focus:ring-ring"
          />
        </label>
        <label class="block flex-1">
          <span class="mb-1 block text-xs text-muted-foreground">{{ t('settings.maxTokens') }}</span>
          <input
            v-model.number="form.maxTokens"
            type="number"
            min="1"
            class="h-9 w-full rounded-md border bg-card px-3 text-sm outline-none focus:ring-2 focus:ring-ring"
          />
        </label>
      </div>

      <label class="block">
        <span class="mb-1 block text-xs text-muted-foreground">{{ t('settings.language') }}</span>
        <select
          :value="locale"
          class="h-9 w-full rounded-md border bg-card px-3 text-sm outline-none focus:ring-2 focus:ring-ring"
          @change="setLocale(($event.target as HTMLSelectElement).value as Locale)"
        >
          <option v-for="l in locales" :key="l.value" :value="l.value">{{ l.label }}</option>
        </select>
      </label>

      <div class="block">
        <span class="mb-1 block text-xs text-muted-foreground">{{ t('settings.theme') }}</span>
        <div class="flex gap-1 rounded-lg border bg-card p-1">
          <button
            v-for="th in themes"
            :key="th.value"
            type="button"
            class="flex-1 rounded-md px-3 py-1.5 text-sm transition-colors"
            :class="
              theme === th.value
                ? 'bg-primary text-primary-foreground'
                : 'text-muted-foreground hover:bg-accent hover:text-accent-foreground'
            "
            @click="setTheme(th.value)"
          >
            {{ t(th.labelKey) }}
          </button>
        </div>
      </div>

      <div class="flex items-center gap-3">
        <button
          type="button"
          class="h-9 rounded-md bg-primary px-4 text-sm text-primary-foreground hover:opacity-90"
          @click="save"
        >
          {{ t('settings.save') }}
        </button>
        <span v-if="saved" class="text-xs text-primary">{{ t('settings.saved') }}</span>
        <span v-if="error" class="text-xs text-destructive">{{ error }}</span>
      </div>

      <p class="text-xs text-muted-foreground">{{ t('settings.hint') }}</p>
    </div>
  </div>
</template>

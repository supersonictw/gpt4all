<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import * as SettingsService from '../../bindings/github.com/supersonictw/gpt4all-chat/settingsservice'
import AppIcon from './AppIcon.vue'
import PageShell from './PageShell.vue'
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
  { value: 'zh-TW', label: '正體中文' },
]
const themes: { value: Theme; labelKey: string; icon: string }[] = [
  { value: 'light', labelKey: 'theme.light', icon: 'sun' },
  { value: 'dark', labelKey: 'theme.dark', icon: 'moon' },
  { value: 'system', labelKey: 'theme.system', icon: 'monitor' },
]
</script>

<template>
  <PageShell :title="t('settings.title')" :description="t('settings.subtitle')">
    <form class="max-w-2xl" @submit.prevent="save">
      <div class="rounded-xl border bg-card divide-y">
        <div class="p-4 sm:p-5">
          <label for="settings-chat-model" class="mb-2 block text-sm font-medium text-foreground">
            {{ t('settings.chatModel') }}
          </label>
          <input
            id="settings-chat-model"
            v-model="form.chatModelPath"
            type="text"
            class="h-10 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
          />
        </div>

        <div class="p-4 sm:p-5">
          <label for="settings-embedding-model" class="mb-2 block text-sm font-medium text-foreground">
            {{ t('settings.embeddingModel') }}
          </label>
          <input
            id="settings-embedding-model"
            v-model="form.embeddingModelPath"
            type="text"
            class="h-10 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
          />
        </div>

        <div class="grid gap-4 p-4 sm:grid-cols-2 sm:p-5">
          <div>
            <label for="settings-server-port" class="mb-2 block text-sm font-medium text-foreground">
              {{ t('settings.serverPort') }}
            </label>
            <input
              id="settings-server-port"
              v-model.number="form.serverPort"
              type="number"
              min="1"
              max="65535"
              class="h-10 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
            />
          </div>
          <div>
            <label for="settings-max-tokens" class="mb-2 block text-sm font-medium text-foreground">
              {{ t('settings.maxTokens') }}
            </label>
            <input
              id="settings-max-tokens"
              v-model.number="form.maxTokens"
              type="number"
              min="1"
              class="h-10 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
            />
          </div>
        </div>

        <div class="p-4 sm:p-5">
          <label for="settings-language" class="mb-2 block text-sm font-medium text-foreground">
            {{ t('settings.language') }}
          </label>
          <select
            id="settings-language"
            :value="locale"
            class="h-10 w-full rounded-lg border border-input bg-card px-3 text-sm text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
            @change="setLocale(($event.target as HTMLSelectElement).value as Locale)"
          >
            <option v-for="l in locales" :key="l.value" :value="l.value">{{ l.label }}</option>
          </select>
        </div>

        <div class="p-4 sm:p-5">
          <span id="settings-theme-label" class="mb-2 block text-sm font-medium text-foreground">
            {{ t('settings.theme') }}
          </span>
          <div class="grid gap-2 sm:grid-cols-3" role="group" aria-labelledby="settings-theme-label">
            <button
              v-for="th in themes"
              :key="th.value"
              type="button"
              :aria-pressed="theme === th.value"
              class="flex items-center justify-center gap-2 rounded-lg border px-3 py-2 text-sm font-medium transition-colors duration-150"
              :class="
                theme === th.value
                  ? 'border-primary bg-accent text-accent-foreground'
                  : 'border-border bg-card text-muted-foreground hover:bg-accent/50'
              "
              @click="setTheme(th.value)"
            >
              <AppIcon :name="th.icon" :size="16" />
              {{ t(th.labelKey) }}
            </button>
          </div>
        </div>
      </div>

      <div class="mt-4 flex flex-wrap items-center gap-3">
        <button
          type="submit"
          class="rounded-lg bg-primary px-3 py-2 text-sm font-medium text-primary-foreground transition-colors duration-150 hover:bg-primary/90"
        >
          {{ t('settings.save') }}
        </button>
        <span v-if="saved" role="status" class="inline-flex items-center gap-1.5 text-sm text-primary">
          <AppIcon name="check" :size="16" />
          {{ t('settings.saved') }}
        </span>
      </div>

      <p v-if="error" role="alert" class="mt-3 text-sm text-destructive">
        {{ error }}
      </p>
    </form>

    <p class="mt-3 max-w-2xl text-xs leading-5 text-muted-foreground">
      {{ t('settings.hint') }}
    </p>
  </PageShell>
</template>

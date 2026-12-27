<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { Events } from '@wailsio/runtime'
import { useTheme, type Theme } from './composables/useTheme'
import * as ChatService from '../bindings/github.com/supersonictw/gpt4all-wails/chatservice'
import ModelsView from './components/ModelsView.vue'
import DocsView from './components/DocsView.vue'
import ServerView from './components/ServerView.vue'
import SettingsView from './components/SettingsView.vue'
import * as SettingsService from '../bindings/github.com/supersonictw/gpt4all-wails/settingsservice'
import { initI18n, useI18n, type Locale } from './i18n'
import * as LocalDocsService from '../bindings/github.com/supersonictw/gpt4all-wails/localdocsservice'
import type { Collection } from '../bindings/github.com/supersonictw/gpt4all-wails/store/models'
interface RAGSourceInfo {
  document: string
  score: number
}
import type { Chat, Message } from '../bindings/github.com/supersonictw/gpt4all-wails/store/models'

const { theme, setTheme, initTheme } = useTheme()
const { t, locale, setLocale } = useI18n()

const view = ref<'chat' | 'models' | 'docs' | 'server' | 'settings'>('chat')
const toolsEnabled = ref(false)
const collections = ref<Collection[]>([])
const activeCollectionID = ref<number>(0)
const ragSources = ref<RAGSourceInfo[]>([])

const chats = ref<Chat[]>([])
const activeChatID = ref<number | null>(null)
const messages = ref<Message[]>([])
const streaming = ref('')
const generating = ref(false)

const modelPath = ref('')
const modelStatus = ref('')
const input = ref('')
const error = ref('')

let offs: (() => void)[] = []

onMounted(async () => {
  initTheme()
  initI18n()
  offs = [
    Events.On('inference-token', (e) => {
      streaming.value += (e as { data: string }).data ?? ''
    }),
    Events.On('inference-done', async () => {
      generating.value = false
      streaming.value = ''
      ragSources.value = []
      await loadMessages()
      await refreshChats()
    }),
    Events.On('inference-error', (e) => {
      generating.value = false
      streaming.value = ''
      error.value = (e as { data: string }).data ?? 'unknown error'
    }),
    Events.On('rag-sources', (e) => {
      try {
        ragSources.value = JSON.parse((e as { data: string }).data ?? '[]')
      } catch {
        ragSources.value = []
      }
    }),
  ]
  await refreshChats()
  collections.value = (await LocalDocsService.ListCollections()) ?? []
  try {
    const s = await SettingsService.GetSettings()
    if (s.chatModelPath) modelPath.value = s.chatModelPath
  } catch { /* settings optional */ }
})

onUnmounted(() => {
  offs.forEach((off) => off())
})

async function refreshChats() {
  chats.value = (await ChatService.ListChats()) ?? []
  if (activeChatID.value === null && chats.value.length > 0) {
    await selectChat(chats.value[0].ID)
  }
}

async function selectChat(id: number) {
  activeChatID.value = id
  await loadMessages()
}

async function loadMessages() {
  if (activeChatID.value === null) {
    messages.value = []
    return
  }
  messages.value = (await ChatService.GetMessages(activeChatID.value)) ?? []
}

async function newChat() {
  const chat = await ChatService.CreateChat('New chat')
  activeChatID.value = chat.ID
  messages.value = []
  await refreshChats()
}

async function deleteChat(id: number) {
  await ChatService.DeleteChat(id)
  if (activeChatID.value === id) {
    activeChatID.value = null
    messages.value = []
  }
  await refreshChats()
}

function useModel(path: string) {
  modelPath.value = path
  view.value = 'chat'
  loadModel()
}

async function loadModel() {
  modelStatus.value = t('chat.loading')
  error.value = ''
  try {
    await ChatService.LoadModel(modelPath.value)
    modelStatus.value = t('chat.modelLoaded')
  } catch (err) {
    modelStatus.value = t('chat.loadFailed')
    error.value = String(err)
  }
}

async function send() {
  const content = input.value.trim()
  if (!content || generating.value) return
  error.value = ''

  if (activeChatID.value === null) {
    await newChat()
  }
  const chatID = activeChatID.value
  if (chatID === null) return

  // Optimistic user message; the persisted copy replaces it on done.
  messages.value.push({
    ID: -Date.now(),
    ChatID: chatID,
    Role: 'user',
    Content: content,
    CreatedAt: new Date().toISOString(),
  })
  input.value = ''
  generating.value = true
  streaming.value = ''

  try {
    if (toolsEnabled.value) {
      await ChatService.SendMessageWithTools(chatID, content)
    } else if (activeCollectionID.value !== 0) {
      await ChatService.SendMessageWithDocs(chatID, content, activeCollectionID.value, 256)
    } else {
      await ChatService.SendMessage(chatID, content, 256)
    }
  } catch (err) {
    generating.value = false
    error.value = String(err)
  }
}

const options: { value: Theme; labelKey: string }[] = [
  { value: 'light', labelKey: 'theme.light' },
  { value: 'dark', labelKey: 'theme.dark' },
  { value: 'system', labelKey: 'theme.system' },
]

function toggleLocale() {
  setLocale(locale.value === 'en' ? 'zh-TW' : 'en')
}
</script>

<template>
  <div class="flex h-full flex-col bg-background text-foreground">
    <header class="flex items-center justify-between border-b px-4 py-2">
      <div class="flex items-center gap-4">
        <h1 class="text-base font-semibold">GPT4All Wails</h1>
        <nav class="flex gap-1 rounded-lg border bg-card p-1">
          <button
            v-for="v in (['chat', 'models', 'docs', 'server', 'settings'] as const)"
            :key="v"
            type="button"
            class="rounded-md px-3 py-0.5 text-xs capitalize transition-colors"
            :class="
              view === v
                ? 'bg-primary text-primary-foreground'
                : 'text-muted-foreground hover:bg-accent hover:text-accent-foreground'
            "
            @click="view = v"
          >
            {{ t('tabs.' + v) }}
          </button>
        </nav>
      </div>
      <div class="flex gap-1 rounded-lg border bg-card p-1">
        <button
          v-for="option in options"
          :key="option.value"
          type="button"
          class="rounded-md px-2 py-0.5 text-xs transition-colors"
          :class="
            theme === option.value
              ? 'bg-primary text-primary-foreground'
              : 'text-muted-foreground hover:bg-accent hover:text-accent-foreground'
          "
          @click="setTheme(option.value)"
        >
          {{ t(option.labelKey) }}
        </button>
      </div>
      <button
        type="button"
        class="ml-2 rounded-md border px-2 py-1 text-xs text-muted-foreground hover:bg-accent"
        :title="t('settings.language')"
        @click="toggleLocale"
      >
        {{ locale === 'en' ? 'EN' : '繁中' }}
      </button>
    </header>

    <div class="flex min-h-0 flex-1">
      <!-- Sidebar -->
      <aside class="flex w-56 flex-col border-r bg-card">
        <button
          type="button"
          class="m-2 rounded-md bg-primary px-3 py-2 text-sm text-primary-foreground hover:opacity-90"
          @click="newChat"
        >
          {{ t('chat.newChat') }}
        </button>
        <div class="min-h-0 flex-1 overflow-y-auto px-2 pb-2">
          <div
            v-for="chat in chats"
            :key="chat.ID"
            class="group mb-1 flex cursor-pointer items-center justify-between rounded-md px-2 py-1.5 text-sm"
            :class="chat.ID === activeChatID ? 'bg-accent text-accent-foreground' : 'hover:bg-accent/50'"
            @click="selectChat(chat.ID)"
          >
            <span class="truncate">{{ chat.Name }}</span>
            <button
              type="button"
              class="ml-1 hidden shrink-0 text-muted-foreground hover:text-destructive group-hover:block"
              title="Delete chat"
              @click.stop="deleteChat(chat.ID)"
            >
              ×
            </button>
          </div>
          <p v-if="chats.length === 0" class="px-2 py-1 text-xs text-muted-foreground">{{ t('chat.noChats') }}</p>
        </div>
      </aside>

      <!-- Main -->
      <ModelsView v-if="view === 'models'" @use-model="useModel" />
      <DocsView v-else-if="view === 'docs'" />
      <ServerView v-else-if="view === 'server'" />
      <SettingsView v-else-if="view === 'settings'" />
      <main v-else class="flex min-w-0 flex-1 flex-col gap-3 p-4">
        <section class="flex items-center gap-2">
          <input
            v-model="modelPath"
            type="text"
            :placeholder="t('chat.modelPathPlaceholder')"
            class="h-8 flex-1 rounded-md border bg-card px-3 text-xs outline-none focus:ring-2 focus:ring-ring"
          />
          <button
            type="button"
            class="h-8 rounded-md bg-primary px-3 text-xs text-primary-foreground hover:opacity-90"
            @click="loadModel"
          >
            {{ t('chat.loadModel') }}
          </button>
          <span class="text-xs text-muted-foreground">{{ modelStatus }}</span>
        </section>

        <section class="flex items-center gap-2">
          <label class="text-xs text-muted-foreground">{{ t('chat.localDocs') }}</label>
          <select
            v-model="activeCollectionID"
            class="h-8 rounded-md border bg-card px-2 text-xs outline-none focus:ring-2 focus:ring-ring"
          >
            <option :value="0">{{ t('chat.none') }}</option>
            <option v-for="c in collections" :key="c.ID" :value="c.ID">{{ c.Name }}</option>
          </select>
          <span v-if="activeCollectionID !== 0" class="text-xs text-muted-foreground">
            {{ t('chat.citeHint') }}
          </span>
          <label class="ml-auto flex items-center gap-1 text-xs text-muted-foreground">
            <input v-model="toolsEnabled" type="checkbox" class="accent-primary" />
            {{ t('chat.tools') }}
          </label>
        </section>

        <section class="min-h-0 flex-1 space-y-3 overflow-y-auto rounded-md border bg-card p-4">
          <p v-if="messages.length === 0 && !streaming" class="text-sm text-muted-foreground">
            {{ t('chat.empty') }}
          </p>
          <div
            v-for="m in messages"
            :key="m.ID"
            class="flex"
            :class="m.Role === 'user' ? 'justify-end' : 'justify-start'"
          >
            <div
              class="max-w-[80%] whitespace-pre-wrap rounded-lg px-3 py-2 text-sm"
              :class="m.Role === 'user' ? 'bg-primary text-primary-foreground' : 'bg-secondary text-secondary-foreground'"
            >
              {{ m.Content }}
            </div>
          </div>
          <div v-if="streaming" class="flex justify-start">
            <div class="max-w-[80%] whitespace-pre-wrap rounded-lg bg-secondary px-3 py-2 text-sm text-secondary-foreground">
              {{ streaming }}<span class="animate-pulse">▍</span>
            </div>
          </div>
          <div v-if="ragSources.length > 0" class="flex justify-start">
            <div class="max-w-[80%] rounded-lg border border-dashed px-3 py-2 text-xs text-muted-foreground">
              {{ t('chat.sources') }}
              <span v-for="(s, i) in ragSources" :key="i">[{{ i + 1 }}] {{ s.document }} ({{ s.score.toFixed(2) }}) </span>
            </div>
          </div>
        </section>

        <p v-if="error" class="text-xs text-destructive">{{ error }}</p>

        <section class="flex items-end gap-2">
          <textarea
            v-model="input"
            rows="2"
            :placeholder="t('chat.placeholder')"
            class="min-h-10 flex-1 resize-none rounded-md border bg-card p-2 text-sm outline-none focus:ring-2 focus:ring-ring"
            @keydown.enter.exact.prevent="send"
          ></textarea>
          <button
            type="button"
            class="h-9 rounded-md bg-primary px-4 text-sm text-primary-foreground hover:opacity-90 disabled:opacity-50"
            :disabled="generating || !input.trim()"
            @click="send"
          >
            {{ generating ? t('chat.generating') : t('chat.send') }}
          </button>
        </section>
      </main>
    </div>
  </div>
</template>

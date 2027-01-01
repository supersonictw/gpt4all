<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref } from 'vue'
import { Events } from '@wailsio/runtime'
import { useTheme } from './composables/useTheme'
import * as ChatService from '../bindings/github.com/supersonictw/gpt4all-chat/chatservice'
import AppIcon from './components/AppIcon.vue'
import AppSidebar from './components/AppSidebar.vue'
import ModelsView from './components/ModelsView.vue'
import DocsView from './components/DocsView.vue'
import ServerView from './components/ServerView.vue'
import SettingsView from './components/SettingsView.vue'
import * as SettingsService from '../bindings/github.com/supersonictw/gpt4all-chat/settingsservice'
import { initI18n, useI18n } from './i18n'
import * as LocalDocsService from '../bindings/github.com/supersonictw/gpt4all-chat/localdocsservice'
import type { Collection, Chat, Message } from '../bindings/github.com/supersonictw/gpt4all-chat/store/models'

interface RAGSourceInfo {
  document: string
  score: number
}

type View = 'chat' | 'models' | 'docs' | 'server' | 'settings'
type ModelState = 'unloaded' | 'loading' | 'loaded' | 'error'

const { initTheme } = useTheme()
const { t } = useI18n()

const view = ref<View>('chat')
const sidebarOpen = ref(false)
const sidebarCollapsed = ref(false)
const sidebarToggleEl = ref<HTMLButtonElement | null>(null)
const chatQuery = ref('')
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
const modelState = ref<ModelState>('unloaded')
const input = ref('')
const error = ref('')
const composerEl = ref<HTMLTextAreaElement | null>(null)

let offs: (() => void)[] = []

const filteredChats = computed(() => {
  const query = chatQuery.value.trim().toLocaleLowerCase()
  if (!query) return chats.value
  return chats.value.filter((chat) => chat.Name.toLocaleLowerCase().includes(query))
})

const modelName = computed(() => {
  const parts = modelPath.value.split(/[\\/]/)
  return parts[parts.length - 1] || ''
})

const modelStateText = computed(() => {
  if (modelState.value === 'loading') return t('chat.loading')
  if (modelState.value === 'error') return t('chat.loadFailed')
  if (modelState.value === 'loaded') {
    return modelName.value ? `${t('chat.modelLoaded')}: ${modelName.value}` : t('chat.modelLoaded')
  }
  return t('chat.noModel')
})

const modelDotClass = computed(() => {
  if (modelState.value === 'loaded') return 'bg-primary'
  if (modelState.value === 'loading') return 'bg-warning'
  if (modelState.value === 'error') return 'bg-destructive'
  return 'bg-muted-foreground'
})

onMounted(async () => {
  initTheme()
  initI18n()
  window.addEventListener('keydown', handleGlobalKeydown)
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
  await nextTick()
  resizeComposer()
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleGlobalKeydown)
  offs.forEach((off) => off())
})

async function refreshChats() {
  chats.value = (await ChatService.ListChats()) ?? []
  if (activeChatID.value === null && chats.value.length > 0) {
    await selectChat(chats.value[0].ID, false)
  }
}

async function selectChat(id: number, switchToChat = true) {
  activeChatID.value = id
  if (switchToChat) view.value = 'chat'
  sidebarOpen.value = false
  await loadMessages()
  void nextTick(resizeComposer)
}

async function loadMessages() {
  if (activeChatID.value === null) {
    messages.value = []
    return
  }
  messages.value = (await ChatService.GetMessages(activeChatID.value)) ?? []
}

async function newChat() {
  const chat = await ChatService.CreateChat(t('chat.newChat'))
  activeChatID.value = chat.ID
  messages.value = []
  view.value = 'chat'
  sidebarOpen.value = false
  await refreshChats()
  void nextTick(resizeComposer)
}

async function deleteChat(id: number) {
  await ChatService.DeleteChat(id)
  if (activeChatID.value === id) {
    activeChatID.value = null
    messages.value = []
  }
  await refreshChats()
}

function selectView(next: View) {
  view.value = next
  sidebarOpen.value = false
  if (next === 'chat') {
    void nextTick(resizeComposer)
  }
}

function openSidebar() {
  if (window.matchMedia('(min-width: 768px)').matches) {
    sidebarCollapsed.value = false
  } else {
    sidebarOpen.value = true
  }
  void nextTick(() => document.getElementById('app-sidebar')?.focus())
}

function closeSidebar() {
  if (window.matchMedia('(min-width: 768px)').matches) {
    sidebarCollapsed.value = true
  }
  sidebarOpen.value = false
  void nextTick(() => sidebarToggleEl.value?.focus())
}

function handleGlobalKeydown(event: KeyboardEvent) {
  if (event.key !== 'Escape' || event.defaultPrevented || event.isComposing) return
  const desktop = window.matchMedia('(min-width: 768px)').matches
  if ((desktop && !sidebarCollapsed.value) || (!desktop && sidebarOpen.value)) {
    event.preventDefault()
    closeSidebar()
  }
}

function useModel(path: string) {
  modelPath.value = path
  selectView('chat')
  loadModel()
}

async function loadModel() {
  const path = modelPath.value.trim()
  if (!path) {
    modelState.value = 'error'
    error.value = t('chat.loadErrorHint')
    return
  }
  modelPath.value = path
  modelState.value = 'loading'
  error.value = ''
  try {
    await ChatService.LoadModel(path)
    modelState.value = 'loaded'
  } catch (err) {
    modelState.value = 'error'
    error.value = `${t('chat.loadFailed')}: ${String(err)}`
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
  void nextTick(resizeComposer)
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

function resizeComposer() {
  const el = composerEl.value
  if (!el) return
  el.style.height = '0px'
  el.style.height = `${Math.min(Math.max(el.scrollHeight, 40), 160)}px`
}
</script>

<template>
  <div class="flex h-full min-h-0 bg-background text-foreground">
    <AppSidebar
      v-model:query="chatQuery"
      :open="sidebarOpen"
      :collapsed="sidebarCollapsed"
      :view="view"
      :chats="filteredChats"
      :active-chat-id="activeChatID"
      @new-chat="newChat"
      @select-chat="selectChat"
      @delete-chat="deleteChat"
      @select-view="selectView"
      @close="closeSidebar"
    />

    <div class="relative flex min-h-0 min-w-0 flex-1">
      <button
        ref="sidebarToggleEl"
        type="button"
        class="fixed left-3 top-3 z-30 h-10 w-10 items-center justify-center rounded-full border border-input bg-card text-muted-foreground transition-colors duration-150 hover:bg-accent hover:text-accent-foreground md:h-9 md:w-9"
        :class="[
          sidebarOpen ? 'hidden' : 'flex',
          sidebarCollapsed ? 'md:flex' : 'md:hidden',
        ]"
        :title="t('chat.openSidebar')"
        :aria-label="t('chat.openSidebar')"
        :aria-expanded="sidebarOpen && !sidebarCollapsed"
        aria-controls="app-sidebar"
        @click="openSidebar"
      >
        <AppIcon name="menu" :size="18" />
      </button>

      <div class="flex min-h-0 min-w-0 flex-1 flex-col">
        <ModelsView v-if="view === 'models'" @use-model="useModel" />
        <DocsView v-else-if="view === 'docs'" />
        <ServerView v-else-if="view === 'server'" />
        <SettingsView v-else-if="view === 'settings'" />

        <main v-else class="flex min-h-0 min-w-0 flex-1 flex-col">
          <section class="min-h-0 flex-1 overflow-y-auto">
            <div class="mx-auto flex min-h-full w-full max-w-[860px] flex-col px-4 pb-6 pt-16 md:px-8 md:pb-8 md:pt-16">
              <div
                v-if="messages.length === 0 && !streaming"
                class="flex flex-1 flex-col items-center justify-center py-10 text-center"
              >
                <AppIcon name="leaf" :size="34" class="mb-4 text-primary" />
                <h2 class="font-serif text-3xl font-semibold tracking-[-0.02em] text-foreground">
                  {{ t('chat.welcomeTitle') }}
                </h2>
                <p class="mt-3 max-w-md text-sm leading-6 text-muted-foreground">
                  {{ t('chat.welcomeBody') }}
                </p>
                <button
                  type="button"
                  class="mt-6 inline-flex h-10 items-center gap-2 rounded-lg bg-primary px-4 text-sm font-medium text-primary-foreground transition-colors duration-150 hover:bg-primary/90"
                  @click="selectView('models')"
                >
                  <AppIcon name="models" :size="16" />
                  {{ t('chat.browseModels') }}
                </button>
              </div>

              <div v-else class="space-y-6">
                <div
                  v-for="m in messages"
                  :key="m.ID"
                  class="flex"
                  :class="m.Role === 'user' ? 'justify-end' : 'justify-start'"
                >
                  <div
                    v-if="m.Role === 'user'"
                    class="max-w-[85%] rounded-[12px] rounded-br-[4px] bg-primary px-4 py-3 text-sm leading-6 text-primary-foreground md:max-w-[82%]"
                  >
                    <span class="sr-only">{{ t('chat.you') }}: </span>
                    <span class="whitespace-pre-wrap">{{ m.Content }}</span>
                  </div>
                  <div v-else class="flex min-w-0 items-start gap-3">
                    <div class="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-accent text-accent-foreground">
                      <AppIcon name="leaf" :size="16" />
                    </div>
                    <div class="min-w-0 flex-1">
                      <div class="mb-1 text-xs font-medium text-muted-foreground">{{ t('chat.assistant') }}</div>
                      <div class="msg-prose whitespace-pre-wrap text-foreground">{{ m.Content }}</div>
                    </div>
                  </div>
                </div>

                <div v-if="streaming" class="flex items-start gap-3">
                  <div class="mt-0.5 flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-accent text-accent-foreground">
                    <AppIcon name="leaf" :size="16" />
                  </div>
                  <div class="min-w-0 flex-1">
                    <div class="mb-1 flex items-center gap-2 text-xs font-medium text-muted-foreground">
                      {{ t('chat.assistant') }}
                      <span role="status" class="text-primary">{{ t('chat.generating') }}</span>
                    </div>
                    <div class="msg-prose whitespace-pre-wrap text-foreground">
                      {{ streaming }}<span class="streaming-cursor" aria-hidden="true"></span>
                    </div>
                  </div>
                </div>
              </div>

              <Transition name="source-reveal">
                <section
                  v-if="ragSources.length > 0"
                  class="source-strip mt-6 border-y border-border py-3"
                  :aria-label="t('chat.sources')"
                >
                  <h3 class="sr-only">{{ t('chat.sources') }}</h3>
                  <ul class="flex flex-wrap items-baseline gap-x-5 gap-y-2">
                    <li
                      v-for="(s, i) in ragSources"
                      :key="i"
                      class="flex w-full min-w-0 items-baseline gap-1.5 sm:w-auto sm:max-w-[28rem]"
                    >
                      <AppIcon name="leaf" :size="12" class="shrink-0 self-center text-source" />
                      <span class="source-title min-w-0 truncate text-sm font-medium" :title="s.document">
                        {{ s.document }}
                      </span>
                      <span class="shrink-0 text-xs tabular-nums text-muted-foreground">
                        {{ t('chat.relevance') }} {{ s.score.toFixed(2) }}
                      </span>
                    </li>
                  </ul>
                </section>
              </Transition>

              <p
                v-if="error"
                role="alert"
                class="mt-4 flex items-start gap-2 rounded-lg bg-secondary px-3 py-2 text-sm text-destructive"
              >
                <AppIcon name="alert" :size="16" class="mt-0.5" />
                <span>{{ error }}</span>
              </p>
            </div>
          </section>

          <footer class="safe-bottom shrink-0 border-t bg-background px-4 pt-3 md:px-8">
            <div class="mx-auto w-full max-w-[860px]">
              <details class="group mb-2 rounded-lg border bg-card text-xs">
                <summary class="flex cursor-pointer list-none items-center justify-between gap-2 rounded-lg px-3 py-2 font-medium text-muted-foreground hover:text-foreground [&::-webkit-details-marker]:hidden">
                  <span class="flex min-w-0 items-center gap-2">
                    <AppIcon name="settings" :size="14" />
                    <span class="h-2 w-2 shrink-0 rounded-full" :class="modelDotClass" aria-hidden="true"></span>
                    <span class="truncate">{{ modelStateText }}</span>
                  </span>
                  <span class="shrink-0">{{ t('chat.modelOptions') }}</span>
                  <AppIcon name="chevron-down" :size="14" class="shrink-0" />
                </summary>
                <div class="space-y-3 border-t px-3 py-3">
                  <label class="block">
                    <span class="mb-1 block text-xs text-muted-foreground">{{ t('chat.modelPath') }}</span>
                    <div class="flex flex-col gap-2 sm:flex-row">
                      <input
                        v-model="modelPath"
                        type="text"
                        :placeholder="t('chat.modelPathPlaceholder')"
                        class="h-9 min-w-0 flex-1 rounded-lg border border-input bg-card px-3 text-xs outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
                      />
                      <button
                        type="button"
                        class="inline-flex h-9 shrink-0 items-center justify-center gap-2 rounded-lg bg-primary px-3 text-xs font-medium text-primary-foreground hover:bg-primary/90 disabled:opacity-50"
                        :disabled="modelState === 'loading'"
                        @click="loadModel"
                      >
                        <AppIcon :name="modelState === 'loading' ? 'loader' : 'models'" :size="14" :class="modelState === 'loading' ? 'animate-spin' : ''" />
                        {{ t('chat.loadModel') }}
                      </button>
                    </div>
                  </label>

                  <div class="flex flex-col gap-3 sm:flex-row sm:items-end">
                    <label class="block sm:flex-1">
                      <span class="mb-1 block text-xs text-muted-foreground">{{ t('chat.localDocs') }}</span>
                      <select
                        v-model="activeCollectionID"
                        class="h-9 w-full rounded-lg border border-input bg-card px-2 text-xs outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
                      >
                        <option :value="0">{{ t('chat.none') }}</option>
                        <option v-for="c in collections" :key="c.ID" :value="c.ID">{{ c.Name }}</option>
                      </select>
                    </label>
                    <label class="flex h-9 items-center gap-2 text-xs text-muted-foreground">
                      <input v-model="toolsEnabled" type="checkbox" class="h-4 w-4 accent-primary" />
                      {{ t('chat.tools') }}
                    </label>
                  </div>
                  <p v-if="activeCollectionID !== 0" class="text-xs text-muted-foreground">{{ t('chat.citeHint') }}</p>
                  <p v-if="modelState === 'error'" class="text-xs text-destructive">{{ t('chat.loadErrorHint') }}</p>
                </div>
              </details>

              <div class="rounded-[26px] border border-input bg-card p-2 transition-colors duration-150 focus-within:border-primary focus-within:ring-2 focus-within:ring-primary/20">
                <div class="flex items-end gap-2">
                  <textarea
                    ref="composerEl"
                    v-model="input"
                    rows="1"
                    :placeholder="t('chat.placeholder')"
                    class="max-h-40 min-h-[40px] flex-1 resize-none bg-transparent px-3 py-2 text-sm leading-6 outline-none"
                    @input="resizeComposer"
                    @keydown.enter.exact.prevent="send"
                  ></textarea>
                  <button
                    type="button"
                    class="mb-0.5 flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-primary text-primary-foreground transition-colors duration-150 hover:bg-primary/90 disabled:cursor-not-allowed disabled:opacity-40"
                    :disabled="generating || !input.trim()"
                    :aria-label="generating ? t('chat.generating') : t('chat.send')"
                    @click="send"
                  >
                    <AppIcon :name="generating ? 'loader' : 'send'" :size="17" :class="generating ? 'animate-spin' : ''" />
                  </button>
                </div>
              </div>
              <p class="mt-2 px-2 text-center text-[11px] leading-4 text-muted-foreground">{{ t('chat.enterHint') }}</p>
            </div>
          </footer>
        </main>
      </div>
    </div>
  </div>
</template>

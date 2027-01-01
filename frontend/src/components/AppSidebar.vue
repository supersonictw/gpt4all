<script setup lang="ts">
import AppIcon from './AppIcon.vue'
import { useI18n } from '../i18n'
import { useTheme, type Theme } from '../composables/useTheme'
import type { Chat } from '../../bindings/github.com/supersonictw/gpt4all-chat/store/models'

type View = 'chat' | 'models' | 'docs' | 'server' | 'settings'

const props = defineProps<{
  open: boolean
  collapsed: boolean
  view: View
  chats: Chat[]
  activeChatId: number | null
  query: string
}>()

const emit = defineEmits<{
  (e: 'update:query', value: string): void
  (e: 'new-chat'): void
  (e: 'select-chat', id: number): void
  (e: 'delete-chat', id: number): void
  (e: 'select-view', view: View): void
  (e: 'close'): void
}>()

const { t, locale, setLocale } = useI18n()
const { theme, setTheme } = useTheme()

const themeOptions: { value: Theme; labelKey: string; icon: string }[] = [
  { value: 'light', labelKey: 'theme.light', icon: 'sun' },
  { value: 'dark', labelKey: 'theme.dark', icon: 'moon' },
  { value: 'system', labelKey: 'theme.system', icon: 'monitor' },
]

const advancedItems: { value: Exclude<View, 'chat'>; icon: string }[] = [
  { value: 'models', icon: 'models' },
  { value: 'docs', icon: 'docs' },
  { value: 'server', icon: 'server' },
  { value: 'settings', icon: 'settings' },
]

function updateQuery(event: Event) {
  emit('update:query', (event.target as HTMLInputElement).value)
}

function toggleLocale() {
  setLocale(locale.value === 'en' ? 'zh-TW' : 'en')
}

function trapFocus(event: KeyboardEvent) {
  if (!props.open || window.matchMedia('(min-width: 768px)').matches) return
  const container = event.currentTarget as HTMLElement
  const focusable = Array.from(
    container.querySelectorAll<HTMLElement>(
      'button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), summary, a[href], [tabindex]:not([tabindex="-1"])',
    ),
  ).filter((el) => el.getClientRects().length > 0 && getComputedStyle(el).visibility !== 'hidden')

  if (focusable.length === 0) {
    event.preventDefault()
    container.focus()
    return
  }

  const first = focusable[0]
  const last = focusable[focusable.length - 1]
  const active = document.activeElement
  if (event.shiftKey && (active === first || active === container)) {
    event.preventDefault()
    last.focus()
  } else if (!event.shiftKey && active === last) {
    event.preventDefault()
    first.focus()
  }
}
</script>

<template>
  <button
    v-if="open"
    type="button"
    class="fixed inset-0 z-40 bg-black/40 md:hidden"
    :aria-label="t('common.close')"
    @click="emit('close')"
  ></button>

  <aside
    id="app-sidebar"
    class="fixed inset-y-0 left-0 z-50 flex min-h-0 w-[248px] shrink-0 flex-col border-r border-border bg-sidebar text-sidebar-foreground transition-[transform,width] duration-200 ease-out md:static md:z-auto md:translate-x-0"
    :class="[
      open ? 'visible translate-x-0' : 'invisible -translate-x-full',
      collapsed
        ? 'md:invisible md:w-0 md:overflow-hidden md:border-r-0'
        : 'md:visible md:w-[248px]',
    ]"
    :aria-label="t('app.title')"
    tabindex="-1"
    @keydown.tab="trapFocus"
  >
    <div class="flex h-[54px] shrink-0 items-center justify-between gap-2 border-b border-border px-3">
      <button
        type="button"
        class="flex min-w-0 items-center gap-2 rounded-lg text-left"
        @click="emit('select-view', 'chat')"
      >
        <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-border bg-card text-primary">
          <AppIcon name="leaf" :size="18" />
        </span>
        <span class="truncate text-sm font-semibold tracking-[-0.02em]">{{ t('app.title') }}</span>
      </button>
      <button
        type="button"
        class="flex h-9 w-9 shrink-0 items-center justify-center rounded-full text-muted-foreground transition-colors duration-150 hover:bg-accent hover:text-accent-foreground"
        :title="t('chat.closeSidebar')"
        :aria-label="t('chat.closeSidebar')"
        @click="emit('close')"
      >
        <AppIcon name="chevron-left" :size="17" />
      </button>
    </div>

    <div class="shrink-0 space-y-2 border-b border-border p-3">
      <button
        type="button"
        class="flex h-10 w-full items-center gap-2 rounded-lg border px-3 text-sm font-medium transition-colors duration-150"
        :class="view === 'chat'
          ? 'border-primary/30 bg-accent text-accent-foreground'
          : 'border-border bg-card/40 text-foreground hover:bg-accent/60'"
        :aria-current="view === 'chat' ? 'page' : undefined"
        @click="emit('select-view', 'chat')"
      >
        <AppIcon name="chat" :size="16" />
        {{ t('tabs.chat') }}
      </button>

      <button
        type="button"
        class="flex h-9 w-full items-center justify-center gap-2 rounded-lg border border-border bg-card px-3 text-xs font-medium text-foreground transition-colors duration-150 hover:bg-accent hover:text-accent-foreground"
        @click="emit('new-chat')"
      >
        <AppIcon name="plus" :size="15" />
        {{ t('chat.newChat') }}
      </button>

      <div class="relative">
        <AppIcon name="search" :size="14" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" />
        <input
          :value="query"
          type="search"
          :placeholder="t('chat.search')"
          :aria-label="t('chat.search')"
          class="h-9 w-full rounded-lg border border-input bg-card pl-9 pr-3 text-xs text-foreground outline-none focus:border-primary focus:ring-2 focus:ring-primary/20"
          @input="updateQuery"
        />
      </div>
    </div>

    <div class="flex h-10 shrink-0 items-center justify-between px-3">
      <h2 class="text-xs font-medium text-muted-foreground">{{ t('chat.history') }}</h2>
      <span class="text-xs tabular-nums text-muted-foreground">{{ chats.length }}</span>
    </div>

    <nav class="min-h-0 flex-1 overflow-y-auto overscroll-contain px-2 pb-2" :aria-label="t('chat.history')">
      <div
        v-for="chat in chats"
        :key="chat.ID"
        class="group mb-1 flex items-center justify-between gap-1 rounded-lg border px-2 py-2 text-sm transition-colors duration-150"
        :class="chat.ID === activeChatId && view === 'chat'
          ? 'border-primary/30 bg-accent text-accent-foreground'
          : 'border-transparent text-muted-foreground hover:bg-accent/50 hover:text-foreground'"
      >
        <button
          type="button"
          class="flex min-w-0 flex-1 items-center gap-2 rounded text-left"
          @click="emit('select-chat', chat.ID)"
        >
          <AppIcon name="chat" :size="14" class="shrink-0" />
          <span class="truncate">{{ chat.Name }}</span>
        </button>
        <button
          type="button"
          class="rounded p-1.5 text-muted-foreground transition-opacity hover:text-destructive focus:opacity-100 md:opacity-0 md:group-hover:opacity-100 md:group-focus-within:opacity-100"
          :title="t('chat.deleteChat')"
          :aria-label="t('chat.deleteChat')"
          @click.stop="emit('delete-chat', chat.ID)"
        >
          <AppIcon name="trash" :size="14" />
        </button>
      </div>
      <p v-if="chats.length === 0" class="px-3 py-2 text-xs leading-5 text-muted-foreground">
        {{ query ? t('chat.searchNoResults') : t('chat.noChats') }}
      </p>
    </nav>

    <div class="shrink-0 border-t border-border p-2">
      <nav class="space-y-0.5" :aria-label="t('app.title')">
        <button
          v-for="item in advancedItems"
          :key="item.value"
          type="button"
          class="flex w-full items-center gap-2 rounded-lg px-3 py-2 text-xs font-medium transition-colors duration-150"
          :class="view === item.value
            ? 'bg-accent/70 text-accent-foreground'
            : 'text-muted-foreground hover:bg-accent/50 hover:text-foreground'"
          :aria-current="view === item.value ? 'page' : undefined"
          @click="emit('select-view', item.value)"
        >
          <AppIcon :name="item.icon" :size="15" />
          {{ t('tabs.' + item.value) }}
        </button>
      </nav>
    </div>

    <div class="shrink-0 border-t border-border p-2">
      <div class="flex items-center gap-2">
        <div
          class="grid flex-1 grid-cols-3 gap-1 rounded-lg border border-border bg-card p-1"
          role="group"
          :aria-label="t('settings.theme')"
        >
          <button
            v-for="option in themeOptions"
            :key="option.value"
            type="button"
            class="flex h-8 items-center justify-center rounded-md transition-colors duration-150"
            :class="theme === option.value
              ? 'bg-accent text-accent-foreground'
              : 'text-muted-foreground hover:bg-accent/50 hover:text-foreground'"
            :title="t(option.labelKey)"
            :aria-label="t(option.labelKey)"
            :aria-pressed="theme === option.value"
            @click="setTheme(option.value)"
          >
            <AppIcon :name="option.icon" :size="15" />
          </button>
        </div>
        <button
          type="button"
          class="flex h-10 shrink-0 items-center justify-center gap-1.5 rounded-lg border border-input px-2.5 text-xs text-muted-foreground transition-colors duration-150 hover:bg-accent hover:text-accent-foreground"
          :title="t('settings.language')"
          :aria-label="t('settings.language')"
          @click="toggleLocale"
        >
          <AppIcon name="language" :size="15" />
          <span class="text-[11px] font-medium">{{ locale === 'en' ? 'EN' : '正體中文' }}</span>
        </button>
      </div>
    </div>
  </aside>
</template>

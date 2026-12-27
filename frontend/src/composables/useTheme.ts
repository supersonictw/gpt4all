import { ref, watch } from 'vue'

export type Theme = 'light' | 'dark' | 'system'

const STORAGE_KEY = 'gpt4all-wails-theme'

const theme = ref<Theme>('system')

function systemPrefersDark(): boolean {
  return window.matchMedia('(prefers-color-scheme: dark)').matches
}

function applyTheme(t: Theme): void {
  const isDark = t === 'dark' || (t === 'system' && systemPrefersDark())
  document.documentElement.classList.toggle('dark', isDark)
}

function initTheme(): void {
  const stored = localStorage.getItem(STORAGE_KEY)
  if (stored === 'light' || stored === 'dark' || stored === 'system') {
    theme.value = stored
  }
  applyTheme(theme.value)

  watch(theme, (t) => {
    localStorage.setItem(STORAGE_KEY, t)
    applyTheme(t)
  })

  window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
    if (theme.value === 'system') {
      applyTheme('system')
    }
  })
}

export function useTheme() {
  function setTheme(t: Theme): void {
    theme.value = t
  }

  return { theme, setTheme, initTheme }
}

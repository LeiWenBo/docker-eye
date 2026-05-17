import { defineStore } from 'pinia'
import { ref, watch } from 'vue'

export type ThemeMode = 'light' | 'dark' | 'auto'

export const useThemeStore = defineStore('theme', () => {
  const mode = ref<ThemeMode>((localStorage.getItem('theme-mode') as ThemeMode) || 'auto')

  function applyTheme() {
    let resolved: 'light' | 'dark'
    if (mode.value === 'auto') {
      resolved = window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
    } else {
      resolved = mode.value
    }
    document.documentElement.setAttribute('data-theme', resolved)
  }

  function setMode(newMode: ThemeMode) {
    mode.value = newMode
    localStorage.setItem('theme-mode', newMode)
    applyTheme()
  }

  // Watch system preference changes
  function initMediaListener() {
    const mql = window.matchMedia('(prefers-color-scheme: dark)')
    mql.addEventListener('change', () => {
      if (mode.value === 'auto') {
        applyTheme()
      }
    })
  }

  function isDark(): boolean {
    const theme = document.documentElement.getAttribute('data-theme')
    return theme === 'dark'
  }

  return {
    mode,
    setMode,
    applyTheme,
    initMediaListener,
    isDark
  }
})

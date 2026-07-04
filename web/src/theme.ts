// Theme store: light/dark, persisted in localStorage.
// The actual colors live in index.css as CSS variables keyed off
// <html data-theme="...">; this module only flips that attribute.

export type Theme = 'light' | 'dark'

const THEME_KEY = 'notion_theme'

export function getTheme(): Theme {
  const stored = localStorage.getItem(THEME_KEY)
  if (stored === 'light' || stored === 'dark') return stored
  // No explicit choice yet — follow the OS setting
  return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
}

export function applyTheme(theme: Theme): void {
  document.documentElement.dataset.theme = theme
}

export function toggleTheme(): Theme {
  const next: Theme = getTheme() === 'dark' ? 'light' : 'dark'
  localStorage.setItem(THEME_KEY, next)
  applyTheme(next)
  return next
}

// Call once at startup, before React renders, to avoid a light flash.
export function initTheme(): void {
  applyTheme(getTheme())
}

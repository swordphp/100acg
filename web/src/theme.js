// 主题:neon(霓虹赛博·暗) / light(清爽日系·浅)
const KEY = 'theme'

export function getTheme() {
  try {
    return localStorage.getItem(KEY) || 'neon'
  } catch (e) {
    return 'neon'
  }
}

export function setTheme(t) {
  const v = t === 'light' ? 'light' : 'neon'
  document.documentElement.setAttribute('data-theme', v)
  try { localStorage.setItem(KEY, v) } catch (e) { /* ignore */ }
}

export function initTheme() {
  setTheme(getTheme())
}

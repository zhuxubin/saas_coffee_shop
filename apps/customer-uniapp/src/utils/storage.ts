export function readStorage(key: string): string {
  // #ifdef H5
  return window.localStorage.getItem(key) ?? ''
  // #endif
  // #ifndef H5
  return String(uni.getStorageSync(key) ?? '')
  // #endif
}

export function writeStorage(key: string, value: string): void {
  // #ifdef H5
  window.localStorage.setItem(key, value)
  // #endif
  // #ifndef H5
  uni.setStorageSync(key, value)
  // #endif
}

export function removeStorage(key: string): void {
  // #ifdef H5
  window.localStorage.removeItem(key)
  // #endif
  // #ifndef H5
  uni.removeStorageSync(key)
  // #endif
}

export function readJSON<T>(key: string, fallback: T): T {
  const raw = readStorage(key)
  if (!raw) return fallback
  try {
    return JSON.parse(raw) as T
  } catch {
    return fallback
  }
}

export function writeJSON(key: string, value: unknown): void {
  writeStorage(key, JSON.stringify(value))
}

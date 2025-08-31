export function safeJsonParse<T = any>(value: string, fallback: T = value as any): T {
  try {
    return JSON.parse(value)
  } catch {
    return fallback
  }
}
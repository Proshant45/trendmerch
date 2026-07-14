type StoredIdempotencyKey = {
  key: string
  fingerprint: string
}

export function getCheckoutIdempotencyKey(storageKey: string, fingerprint: unknown) {
  const serializedFingerprint = JSON.stringify(fingerprint)
  const stored = sessionStorage.getItem(storageKey)

  if (stored) {
    try {
      const parsed = JSON.parse(stored) as Partial<StoredIdempotencyKey>
      if (parsed.key && parsed.fingerprint === serializedFingerprint) {
        return parsed.key
      }
    } catch {
      // Ignore legacy raw UUIDs and replace them with a request-bound record.
    }
  }

  const key = crypto.randomUUID()
  sessionStorage.setItem(
    storageKey,
    JSON.stringify({ key, fingerprint: serializedFingerprint } satisfies StoredIdempotencyKey),
  )
  return key
}

export function clearCheckoutIdempotencyKey(storageKey: string) {
  sessionStorage.removeItem(storageKey)
}

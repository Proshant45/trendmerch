export function poishaToTaka(poisha: number) {
  return Math.floor((poisha + 50) / 100)
}

export function takaToPoisha(taka: number) {
  return Math.round(taka * 100)
}

export function formatBDT(poisha: number) {
  if (poisha % 100) return `৳${(poisha / 100).toLocaleString("en-BD", { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`
  return `৳${new Intl.NumberFormat("en-BD", { maximumFractionDigits: 0 }).format(poishaToTaka(poisha))}`
}

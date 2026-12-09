export function filterInventory(entries, query, state) {
  const terms = query.trim().toLowerCase().split(/\s+/).filter(Boolean)
  return entries.filter(item => {
    if (state === 'hidden' && item.active) return false
    if (state === 'available' && (!item.active || !(item.available > 0))) return false
    if (state === 'waiting' && (!item.active || item.available > 0)) return false
    const haystack = [item.name,item.cpu,item.gpu,item.memory,item.storage,item.region,item.bandwidth].filter(Boolean).join(' ').toLowerCase()
    return terms.every(term => haystack.includes(term))
  })
}

const lower = value => String(value ?? '').toLocaleLowerCase()

export const emptyCatalogFilters = () => ({
  query: '', region: '', kind: '', minVram: '', maxPrice: '', available: false, sort: 'recommended',
})

export function catalogResults(items, filters) {
  const tokens = lower(filters.query).trim().split(/\s+/).filter(Boolean)
  const budget = filters.maxPrice === '' ? null : Math.round(Number(filters.maxPrice) * 100)
  const vram = filters.minVram === '' ? null : Number(filters.minVram)
  return items.filter(item => {
    const text = lower([item.name,item.gpu,item.cpu,item.region,item.memory,item.storage].join(' '))
    return tokens.every(token => text.includes(token)) &&
      (!filters.region || item.region === filters.region) &&
      (!filters.kind || (filters.kind === 'gpu' ? Boolean(item.gpu?.trim()) : !item.gpu?.trim())) &&
      (!filters.available || item.available > 0) &&
      (vram === null || (Number.isFinite(item.vram_gb) && item.vram_gb >= vram)) &&
      (budget === null || item.price_cents <= budget)
  }).sort((a, b) => {
    if (filters.sort === 'price_asc') return a.price_cents - b.price_cents || b.id - a.id
    if (filters.sort === 'price_desc') return b.price_cents - a.price_cents || b.id - a.id
    if (filters.sort === 'vram') return (b.vram_gb ?? -1) - (a.vram_gb ?? -1) || b.id - a.id
    return Number(b.available > 0) - Number(a.available > 0) || b.id - a.id
  })
}

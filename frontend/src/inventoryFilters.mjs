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

// Catalog-only snapshot. Keep unlisted physical stock separate from currently rentable units.
export const deliverableUnits = item => item.active && Number.isSafeInteger(item.available) ? Math.max(0, item.available) : 0
export const inventoryTotals = entries => ({ models:entries.length, deliverable:entries.reduce((sum,item)=>sum+deliverableUnits(item),0) })
const csvText = value => {
  const text = String(value ?? '')
  // Excel and other spreadsheet readers may execute a cell after skipping whitespace.
  const safe = /^[\s\uFEFF]*[=+@\-＝＋＠－]/u.test(text) || /^[\t\r\n]/.test(text) ? "'" + text : text
  return '"' + safe.replace(/"/g,'""') + '"'
}
const integer = value => Number.isSafeInteger(value) && value >= 0 ? String(value) : ''
const price = value => /^\d{1,8}(?:\.\d{1,2})?$/.test(String(value ?? '')) ? String(value) : ''
export function inventoryCSV(entries) {
  const fields = ['model_id','model_name','region','cpu','gpu','gpu_count','vram_per_gpu_gb','memory','storage','bandwidth','monthly_rate_cny','stock_total','stock_available_to_rent','listing_state']
  const rows = entries.map(item=>[
    integer(item.id), csvText(item.name),csvText(item.region),csvText(item.cpu),csvText(item.gpu),
    integer(item.gpu_count),integer(item.vram_gb),csvText(item.memory),csvText(item.storage),csvText(item.bandwidth),
    price(item.price_monthly),integer(item.stock),integer(deliverableUnits(item)),
    item.active?(deliverableUnits(item)>0?'listed_in_stock':'listed_waitlist'):'unlisted',
  ])
  return '\uFEFF'+[fields,...rows].map(row=>row.join(',')).join('\r\n')+'\r\n'
}

export async function loadOrderPage(fetchEntries, query, page, size) {
  const params = new URLSearchParams(query)
  params.set('limit', size + 1)
  const read = index => {
    params.set('offset', index * size)
    return fetchEntries(params.toString())
  }
  let entries = await read(page)
  // Filtered rows can disappear while another operator is working.
  if (!entries.length && page) {
    entries = await read(--page)
    if (!entries.length && page) entries = await read(page = 0)
  }
  return { rows: entries.slice(0, size), page, hasMore: entries.length > size }
}

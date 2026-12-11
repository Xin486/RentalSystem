import assert from 'node:assert/strict'
import test from 'node:test'
import { loadOrderPage } from '../src/orderPages.mjs'

test('full last page does not offer a blank page; sentinel row is not displayed', async () => {
  for (const count of [25, 26, 50, 51]) {
    const data = Array.from({ length: count }, (_, i) => i + 1)
    const size = 25, page = count >= 50 ? 1 : 0
    const q = new URLSearchParams({ status:'Approved', order_id:'3' })
    const result = await loadOrderPage(raw => {
      const p = new URLSearchParams(raw)
      assert.equal(p.get('status'), 'Approved')
      assert.equal(p.get('order_id'), '3')
      assert.equal(p.get('limit'), '26')
      const start = Number(p.get('offset'))
      return data.slice(start, start + 26)
    }, q, page, size)
    assert.equal(q.has('limit'), false)
    assert.equal(result.page, page)
    assert.equal(result.hasMore, count % size === 1)
    assert.equal(result.rows.length, size)
    assert.equal(result.rows[0], page * size + 1)
  }
})

test('an emptied page retries the previous page, then falls back to page one', async () => {
  for (const [page, data, offsets, expectedPage] of [
    [1, ['remaining'], [25, 0], 0],
    [4, ['remaining'], [100, 75, 0], 0],
    [2, Array.from({ length: 26 }, (_, i) => i), [50, 25], 1],
    [0, [], [0], 0],
  ]) {
    const seen = []
    const result = await loadOrderPage(raw => {
      const start = Number(new URLSearchParams(raw).get('offset'))
      seen.push(start)
      return data.slice(start, start + 26)
    }, {}, page, 25)
    assert.deepEqual(seen, offsets)
    assert.equal(result.page, expectedPage)
    assert.deepEqual(result.rows, data.slice(expectedPage * 25, expectedPage * 25 + 25))
  }
})

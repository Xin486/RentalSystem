import assert from 'node:assert/strict'
import test from 'node:test'
import { recentBeijingDates } from '../src/beijingDates.mjs'
test('date shortcuts use inclusive Beijing calendar days across UTC midnight and year boundaries', () => {
  assert.deepEqual(recentBeijingDates(7, new Date('2026-12-31T16:00:00Z')), {from:'2026-12-26',to:'2027-01-01'})
  assert.deepEqual(recentBeijingDates(30, new Date('2024-02-29T15:59:59Z')), {from:'2024-01-31',to:'2024-02-29'})
})

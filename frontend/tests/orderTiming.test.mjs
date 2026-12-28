import test from 'node:test'
import assert from 'node:assert/strict'
import { applicationTime, waitingTime } from '../src/orderTiming.mjs'
import english from '../src/messages.en.js'
const en=(source,values={})=>(english[source]??source).replace(/\{([a-z]+)\}/g,(_,k)=>String(values[k]))
test('application time is Beijing time in either language; unknown timestamp stays unknown',()=>{
  const source='2026-12-27T16:04:00+00:00'
  assert.match(applicationTime(source,'zh-CN'),/2026.*12.*28.*00:04/)
  assert.match(applicationTime(source,'en'),/12.*28.*2026.*00:04/)
  for (const value of [null,'','invalid','2026-12-27T16:04:00','2026-13-27T16:04:00Z']) assert.equal(applicationTime(value,'en'),'—')
})
test('waiting display uses server seconds, not local clock; valid zero differs from unknown',()=>{
  for(const [seconds,expected] of [[0,'Under 1 min'],[59,'Under 1 min'],[60,'1 min'],[3660,'1 h 1 min'],[90000,'1 d 1 h']])
    assert.equal(waitingTime(seconds,en),expected)
  for(const value of [null,undefined,-1,NaN,1.5,'0']) assert.equal(waitingTime(value,en),'—')
})

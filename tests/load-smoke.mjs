import assert from 'node:assert/strict'
import {performance} from 'node:perf_hooks'

const endpoint = process.env.RENTAL_TEST_URL || 'http://127.0.0.1:18000'
assert.match(endpoint, /^http:\/\/127\.0\.0\.1:\d+$/, 'only run against the local isolated test service')
const millis = []
const n = 120
const concurrency = 12
const start = performance.now()
await Promise.all(Array.from({length:concurrency}, async () => {
  for(let i=0;i<n/concurrency;i++){
    const t=performance.now()
    const r=await fetch(endpoint+'/api/servers',{signal:AbortSignal.timeout(3000)})
    assert.equal(r.status,200)
    assert.equal(Array.isArray(await r.json()),true)
    millis.push(performance.now()-t)
  }
}))
millis.sort((a,b)=>a-b)
console.log(JSON.stringify({requests:millis.length,concurrency,errors:n-millis.length,wall_ms:Math.round(performance.now()-start),p95_ms:Math.round(millis[Math.ceil(n*.95)-1])}))

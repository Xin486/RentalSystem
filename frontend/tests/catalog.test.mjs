import assert from 'node:assert/strict'
import { test } from 'node:test'
import { catalogResults, emptyCatalogFilters } from '../src/catalog.js'
const items = [
 { id:1, name:'A100 节点', gpu:'A100', region:'南京', storage:'2 TB NVMe', vram_gb:80, available:1, price_cents:300010 },
 { id:2, name:'4090 节点', gpu:'RTX 4090', region:'苏州', vram_gb:24, available:0, price_cents:210000 },
 { id:3, name:'CPU 节点', gpu:'', region:'南京', vram_gb:null, available:2, price_cents:80000 },
 { id:4, name:'旧款节点', gpu:'GPU legacy', region:'', vram_gb:null, available:3, price_cents:180000 },
]
const ids = filters => catalogResults(items, {...emptyCatalogFilters(),...filters}).map(i=>i.id)
test('combined GPU, region, text, VRAM and exact monthly budget',()=>{
 assert.deepEqual(ids({query:'a100 南京',kind:'gpu',region:'南京',minVram:48,maxPrice:3000.10}),[1])
 assert.deepEqual(ids({query:'a100 南京',minVram:48,maxPrice:3000.09}),[])
 assert.deepEqual(ids({minVram:24}),[1,2])
})
test('stock sorting, CPU-only mode and preserve input order',()=>{
 assert.deepEqual(ids({available:true,sort:'price_asc'}),[3,4,1])
 assert.deepEqual(ids({kind:'cpu'}),[3])
 assert.deepEqual(ids({sort:'vram'}),[1,2,4,3])
 assert.deepEqual(items.map(i=>i.id),[1,2,3,4])
})

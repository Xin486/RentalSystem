import test from 'node:test'
import assert from 'node:assert/strict'
import { filterInventory } from '../src/inventoryFilters.mjs'
const data = [
  {id:1,name:'训练节点',gpu:'NVIDIA A100',region:'南京',active:true,available:2},
  {id:2,name:'旧训练机',gpu:'NVIDIA A100',region:'苏州',active:false,available:4},
  {id:3,name:'仅候补',cpu:'EPYC',active:true,available:0},
]
test('inventory filters combine hardware and state without treating hidden capacity as rentable', () => {
  const result = (text,mode) => filterInventory(data,text,mode).map(x=>x.id)
  assert.deepEqual(result('a100 南京','available'),[1])
  assert.deepEqual(result('A100','hidden'),[2])
  assert.deepEqual(result('','waiting'),[3])
  assert.deepEqual(result('A100',''),[1,2])
  assert.deepEqual(result('不存在',''),[])
})

test('filtered inventory totals count only rentable capacity and CSV is a minimal, safe snapshot', async () => {
  const { inventoryTotals, inventoryCSV } = await import('../src/inventoryFilters.mjs')
  const entries = [
    {...data[0],name:'  =1+2',cpu:'quoted,"CPU"',region:'南京',memory:'\t@SUM(1)',gpu_count:8,vram_gb:80,stock:3,price_monthly:'3200.50',description:'private configuration',contact:'do-not-export'},
    {...data[1],stock:5,price_monthly:'2000',region:'苏州',gpu_count:null,vram_gb:null},
    {...data[2],stock:1,price_monthly:'1100.00'},
  ]
  assert.deepEqual(inventoryTotals(entries),{models:3,deliverable:2})
  assert.deepEqual(inventoryTotals(filterInventory(entries,'苏州','hidden')),{models:1,deliverable:0})
  const csv = inventoryCSV(entries)
  assert.ok(csv.startsWith('\uFEFFmodel_id,model_name,region'))
  assert.match(csv,/"'  =1\+2"/)
  assert.match(csv,/"quoted,""CPU"""/)
  assert.match(csv,/"'\t@SUM\(1\)"/)
  assert.match(csv,/,8,80,/)
  assert.match(csv,/,3200\.50,3,2,listed_in_stock\r\n/)
  assert.match(csv,/,2000,5,0,unlisted\r\n/)
  assert.match(csv,/,1100\.00,1,0,listed_waitlist\r\n/)
  assert.doesNotMatch(csv,/private configuration|do-not-export|description|contact/)
  const filtered=inventoryCSV(filterInventory(entries,'苏州','hidden'))
  assert.ok(!filtered.includes('南京'));assert.match(filtered,/,"苏州",/)
  assert.match(filtered,/"NVIDIA A100",,,""/)
})

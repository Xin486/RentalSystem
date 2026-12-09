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

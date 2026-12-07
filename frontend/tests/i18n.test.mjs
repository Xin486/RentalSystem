import test from 'node:test'
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import { t, monthsText, setLanguage, serviceMessage } from '../src/i18n.js'
import english from '../src/messages.en.js'

test('language changes labels, counts and duration while dynamic values stay unchanged', () => {
  setLanguage('en')
  assert.equal(t('租赁大厅'), 'Marketplace')
  assert.equal(t('第 {n} 页', {n:3}), 'Page 3')
  assert.equal(monthsText(1), '1 month')
  assert.equal(monthsText(2), '2 months')
  assert.equal(serviceMessage('原密码错误', '密码'),'Incorrect current password.')
  assert.equal(serviceMessage('未知服务文本', '密码'),'Password')
  setLanguage('not-supported')
  assert.equal(t('工单审批'),'Order approvals')
  setLanguage('zh-CN')
  assert.equal(monthsText(1),'1 个月')
  assert.equal(serviceMessage('未知服务文本', '密码'),'未知服务文本')
})

test('built-in Chinese UI literals have an English entry', async () => {
  for (const f of ['App','OrderQuote','OrderTimeline','CustomerNotices']) {
    const s = await readFile(new URL('../src/'+f+'.vue',import.meta.url),'utf8')
    for (const [,key] of s.matchAll(/\bt\('([^']+)'/g)) {
      assert.ok(Object.hasOwn(english,key),f+': missing '+key)
    }
  }
})

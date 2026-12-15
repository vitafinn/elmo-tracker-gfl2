import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import ts from 'typescript'
import {effectScope, ref} from 'vue'
import {setTimeout as delay} from 'node:timers/promises'
const source=fs.readFileSync(new URL('../src/utils/recordSearch.ts',import.meta.url),'utf8')
const js=ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.ESNext}}).outputText
 .replace('from \'vue\'', `from '${import.meta.resolve('vue')}'`)
const {matchesRecord,useRecordedPulls}=await import('data:text/javascript;base64,'+Buffer.from(js).toString('base64'))

test('English and Chinese queries find either display language through table names',()=>{
 assert.ok(matchesRecord('qiong','瓊玖',['Qiongjiu','瓊玖']))
 assert.ok(matchesRecord('瓊','Qiongjiu',['Qiongjiu','瓊玖']))
 assert.ok(matchesRecord('OTS 14','OTs-14'))
 assert.ok(matchesRecord('ｏｔｓ１４','OTs-14'))
 assert.equal(matchesRecord('Vepley','瓊玖',['Qiongjiu']),false)
})
test('missing optional names still allow displayed-name search and clearing',()=>{
 assert.ok(matchesRecord('tol','Tololo',null))
 assert.ok(matchesRecord('  ','Tololo',[]))
 assert.equal(matchesRecord('Qiongjiu','Tololo',undefined),false)
})

function recordedPullsTest(t, size = 50) {
 const owner=effectScope()
 t.after(()=>owner.stop())
 const scope=ref()
 const pageSize=ref(size)
 const calls=[]
 const pulls=owner.run(()=>useRecordedPulls(scope,(...args)=>new Promise((resolve,reject)=>{
  calls.push({args:args.slice(0,4),size:args[5],resolve,reject})
 }),pageSize))
 return {scope,calls,pulls,pageSize}
}
const samplePage=(page=1)=>({records:[{id:'test'}],total:51,page,pageSize:50})

test('recorded pulls fetch a page at a time, debounce queries, and retry the same request',async t=>{
 const {scope,calls,pulls}=recordedPullsTest(t)
 await delay(0)
 assert.equal(calls.length,0)
 scope.value={userId:1,poolType:3,locale:'en'}
 await delay(0)
 assert.deepEqual(calls[0].args,[1,3,'',1])
 calls[0].resolve(samplePage())
 await Promise.resolve()
 assert.equal(pulls.state.value,'ready')
 pulls.page.value=2
 await delay(0)
 assert.deepEqual(calls[1].args,[1,3,'',2])
 pulls.query.value='Qiong'
 pulls.query.value='瓊玖'
 pulls.query.value=' 1001 '
 calls[1].resolve(samplePage(2))
 await delay(0)
 assert.equal(pulls.page.value,1)
 assert.equal(pulls.state.value,'loading')
 assert.equal(pulls.result.value,undefined)
 assert.equal(calls.length,2)
 await delay(260)
 assert.deepEqual(calls[2].args,[1,3,'1001',1])
 calls[2].reject(new Error('offline'))
 await Promise.resolve()
 assert.equal(pulls.state.value,'error')
 pulls.retry()
 await delay(0)
 assert.deepEqual(calls[3].args,[1,3,'1001',1])
 calls[3].resolve(samplePage())
 await Promise.resolve()
 assert.equal(pulls.result.value.pageSize,50)
})

test('recorded pulls ignore old responses after account, pool, locale, or view changes',async t=>{
 const {scope,calls,pulls}=recordedPullsTest(t)
 const en={userId:1,poolType:3,locale:'en'}
 for(const context of [en,{...en,userId:2},{...en,poolType:-7},{...en,locale:'zh-TW'}]) {
  scope.value=context
  await delay(0)
 }
 assert.deepEqual(calls.map(call=>call.args),[[1,3,'',1],[2,3,'',1],[1,-7,'',1],[1,3,'',1]])
 calls[3].resolve({records:[],page:1,pageSize:50,total:0})
 calls[2].reject(new Error('stale failure'))
 calls[1].resolve(samplePage())
 calls[0].resolve(samplePage())
 await Promise.resolve()
 assert.equal(pulls.state.value,'ready')
 assert.equal(pulls.result.value.total,0)
 pulls.retry()
 await delay(0)
 scope.value=undefined
 calls[4].resolve(samplePage())
 await Promise.resolve()
 assert.equal(pulls.state.value,'idle')
 assert.equal(pulls.result.value,undefined)
})

const historyPage = (page, total, ...ids) => ({page, pageSize: 2, total, records: ids.map(id => ({id}))})

test('manual append retains the numbered anchor, ignores repeat activation, and retries the same next page', async t => {
 const {scope,calls,pulls}=recordedPullsTest(t, 2)
 scope.value={userId:1,poolType:3,locale:'en'}
 pulls.page.value=2
 await delay(0)
 const shown=historyPage(2,7,'c','d')
 calls[0].resolve(shown)
 await Promise.resolve()
 assert.equal(calls.length,1)
 const failed=pulls.append()
 await pulls.append()
 assert.deepEqual(calls.map(call=>call.args[3]),[2,3])
 calls[1].reject(new Error('offline'))
 await failed
 assert.equal(pulls.result.value,shown)
 assert.equal(pulls.appendFailed.value,true)
 const retry=pulls.append()
 assert.equal(calls[2].args[3],3)
 calls[2].resolve(historyPage(3,7,'e','f'))
 assert.equal((await retry).index,2)
 assert.equal(pulls.appendFailed.value,false)
 assert.equal(pulls.page.value,2)
 assert.equal(pulls.result.value.page,2)
 assert.equal(pulls.nextPage(pulls.result.value),4)
 const last=pulls.append()
 calls[3].resolve(historyPage(4,7,'g'))
 assert.equal((await last).index,4)
 assert.deepEqual(pulls.result.value.records.map(record=>record.id),['c','d','e','f','g'])
 assert.equal(pulls.nextPage(pulls.result.value),undefined)
 await pulls.append()
 assert.equal(calls.length,4)
})

test('shifted history rebuilds contiguous pages and stale rebuilds cannot cross scopes', async t => {
 const {scope,calls,pulls}=recordedPullsTest(t, 2)
 scope.value={userId:1,poolType:3,locale:'en'}
 await delay(0)
 const shown=historyPage(1,4,'b','c')
 calls[0].resolve(shown)
 await Promise.resolve()
 const grown=pulls.append()
 calls[1].resolve(historyPage(2,5,'c','d'))
 await Promise.resolve()
 assert.equal(pulls.result.value,shown)
 calls[2].resolve(historyPage(1,5,'a','b'))
 await Promise.resolve()
 calls[3].resolve(historyPage(2,5,'c','d'))
 await grown
 assert.deepEqual(pulls.result.value.records.map(record=>record.id),['a','b','c','d'])
 assert.equal(pulls.result.value.total,5)

 const stale=pulls.append()
 calls[4].resolve(historyPage(2,3,'d'))
 await Promise.resolve()
 assert.equal(calls[5].args[3],1)
 scope.value={userId:2,poolType:3,locale:'en'}
 assert.equal(pulls.result.value,undefined)
 await delay(0)
 const other=historyPage(1,1,'other')
 calls[6].resolve(other)
 calls[5].resolve(historyPage(1,3,'b','c'))
 await stale
 assert.equal(pulls.result.value,other)
 assert.equal(calls.length,7)
})

test('append handles a shrinking history that clamps the requested page', async t => {
 const {scope,calls,pulls}=recordedPullsTest(t, 2)
 scope.value={userId:1,poolType:3,locale:'en'}
 await delay(0)
 calls[0].resolve(historyPage(1,4,'a','b'))
 await Promise.resolve()
 const pending=pulls.append()
 calls[1].resolve(historyPage(1,1,'b'))
 await Promise.resolve()
 const shrunk=historyPage(1,1,'b')
 calls[2].resolve(shrunk)
 await pending
 assert.equal(pulls.result.value,shrunk)
 assert.equal(pulls.state.value,'ready')
 assert.equal(pulls.nextPage(pulls.result.value),undefined)
})

test('retry trims the appended range as matches shrink and adopts a clamped anchor', async t => {
 const {scope,calls,pulls}=recordedPullsTest(t, 2)
 scope.value={userId:1,poolType:3,locale:'en'}
 pulls.page.value=2
 await delay(0)
 calls[0].resolve(historyPage(2,8,'c','d'))
 await Promise.resolve()
 for (const [page, ids] of [[3,['e','f']], [4,['g','h']]]) {
  const pending=pulls.append()
  calls.at(-1).resolve(historyPage(page,8,...ids))
  await pending
 }

 pulls.retry()
 await delay(0)
 assert.equal(calls[3].args[3],2)
 calls[3].resolve(historyPage(2,5,'c','d'))
 await Promise.resolve()
 assert.equal(calls[4].args[3],3)
 calls[4].resolve(historyPage(3,5,'e'))
 await delay(0)
 assert.deepEqual(pulls.result.value,historyPage(2,5,'c','d','e'))
 assert.equal(pulls.page.value,2)
 assert.equal(calls.length,5)

 pulls.retry()
 await delay(0)
 assert.equal(calls[5].args[3],2)
 calls[5].resolve(historyPage(1,1,'a'))
 await delay(0)
 assert.deepEqual(pulls.result.value,historyPage(1,1,'a'))
 assert.equal(pulls.page.value,1)
 assert.equal(calls.length,6)

 pulls.retry()
 await delay(0)
 assert.equal(calls[6].args[3],1)
 calls[6].resolve(historyPage(1,0))
 await delay(0)
 assert.deepEqual(pulls.result.value,historyPage(1,0))
 assert.equal(pulls.state.value,'ready')
 assert.equal(calls.length,7)
})

test('retry discards mismatched pages and cancels the window on size or account changes', async t => {
 const {scope,calls,pulls,pageSize}=recordedPullsTest(t, 2)
 scope.value={userId:1,poolType:3,locale:'en'}
 await delay(0)
 calls[0].resolve(historyPage(1,6,'a','b'))
 await Promise.resolve()
 const pending=pulls.append()
 calls[1].resolve(historyPage(2,6,'c','d'))
 await pending
 const visible=pulls.result.value

 pulls.retry()
 await delay(0)
 calls[2].resolve(historyPage(1,6,'a','b'))
 await Promise.resolve()
 calls[3].resolve(historyPage(2,6,'b','c'))
 await delay(0)
 assert.equal(pulls.state.value,'error')
 assert.equal(pulls.result.value,visible)

 pulls.retry()
 await delay(0)
 calls[4].resolve(historyPage(1,6,'a','b'))
 await Promise.resolve()
 assert.equal(calls[5].args[3],2)
 assert.equal(calls[5].size,2)
 pageSize.value=4
 await delay(0)
 assert.equal(calls[6].size,4)
 const resized={...visible,pageSize:4}
 calls[6].resolve(resized)
 calls[5].resolve(historyPage(2,6,'e','f'))
 await delay(0)
 assert.equal(pulls.result.value,resized)
 assert.equal(calls.length,7)

 const append=pulls.append()
 calls[7].resolve({page:2,pageSize:4,total:6,records:[{id:'e'},{id:'f'}]})
 await append
 pulls.retry()
 await delay(0)
 calls[8].resolve(resized)
 await Promise.resolve()
 const stale=calls[9]
 assert.deepEqual(stale.args,[1,3,'',2])
 scope.value={userId:2,poolType:3,locale:'en'}
 assert.equal(pulls.result.value,undefined)
 await delay(0)
 assert.deepEqual(calls[10].args,[2,3,'',1])
 const other={page:1,pageSize:4,total:1,records:[{id:'other'}]}
 calls[10].resolve(other)
 stale.resolve({page:2,pageSize:4,total:6,records:[{id:'e'},{id:'f'}]})
 await delay(0)
 assert.equal(pulls.result.value,other)
 assert.equal(calls.length,11)
})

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

function recordedPullsTest(t) {
 const owner=effectScope()
 t.after(()=>owner.stop())
 const scope=ref()
 const calls=[]
 const pulls=owner.run(()=>useRecordedPulls(scope,(...args)=>new Promise((resolve,reject)=>{
  calls.push({args,resolve,reject})
 })))
 return {scope,calls,pulls}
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

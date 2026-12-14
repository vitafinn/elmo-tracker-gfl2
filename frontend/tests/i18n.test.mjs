import test from 'node:test'
import assert from 'node:assert/strict'
import fs from 'node:fs'
import ts from 'typescript'
async function locale(name) {
 let src=fs.readFileSync(new URL(`../src/i18n/${name}.ts`,import.meta.url),'utf8')
 const extra=src.match(/import extra from '(.+)'/)
 if(extra) {
  const part=fs.readFileSync(new URL(`../src/i18n/${extra[1]}.ts`,import.meta.url),'utf8').replace('export default','const extra =')
  src=src.replace(extra[0],part)
 }
 const js=ts.transpileModule(src,{compilerOptions:{module:ts.ModuleKind.ESNext}}).outputText
 return (await import('data:text/javascript;base64,'+Buffer.from(js).toString('base64'))).default
}
function flatten(obj,prefix='') {return Object.fromEntries(Object.entries(obj).flatMap(([key,value])=>typeof value==='string'?[[prefix+key,value]]:Object.entries(flatten(value,prefix+key+'.'))))}
test('all five locales cover temporary connections, legacy cleanup and import locks', async () => {
 const source = fs.readFileSync(new URL('../src/i18n/savedConnection.ts', import.meta.url), 'utf8')
 const js = ts.transpileModule(source, {compilerOptions: {module: ts.ModuleKind.ESNext}}).outputText
 const {savedConnectionMessages: messages} = await import('data:text/javascript;base64,' + Buffer.from(js).toString('base64'))
 for (const name of ['ja', 'kr', 'zh-CN', 'zh-TW']) {
  for (const key of ['temporary', 'trustReuse', 'scope', 'forgotten', 'historyBusy', 'historyUnavailable']) {
   assert.equal(typeof messages[name][key], 'string', `${name}: ${key}`)
   assert.notEqual(messages[name][key], messages.en[key], `${name}: ${key}`)
  }
 }
})

const english=flatten(await locale('en'))
const params=text=>[...text.matchAll(/\{(\w+)\}/g)].map(match=>match[1]).sort()

test('all five import success locales include matching messages and placeholders', async () => {
 const source = fs.readFileSync(new URL('../src/i18n/importSuccess.ts', import.meta.url), 'utf8')
 const js = ts.transpileModule(source, {compilerOptions: {module: ts.ModuleKind.ESNext}}).outputText
 const {importSuccessMessages: messages} = await import('data:text/javascript;base64,' + Buffer.from(js).toString('base64'))
 assert.deepEqual(Object.keys(messages).sort(), ['en', 'ja', 'kr', 'zh-CN', 'zh-TW'])
 for (const [name, labels] of Object.entries(messages)) {
  assert.deepEqual(Object.keys(labels).sort(), Object.keys(messages.en).sort(), name)
  for (const [key, text] of Object.entries(labels)) {
   assert.ok(text.trim(), `${name}: ${key}`)
   assert.deepEqual(params(text), params(messages.en[key]), `${name}: ${key}`)
  }
 }
})

for (const [name, script] of [['ja', /[ぁ-んァ-ン㐀-鿿]/], ['kr', /[가-힣]/]]) {
 test(`${name} covers all legacy interface labels with matching placeholders`, async () => {
  const translated = flatten(await locale(name))
  for (const [key, value] of Object.entries(english)) {
   assert.ok(translated[key]?.trim(), `missing ${key}`)
   assert.deepEqual(params(translated[key]), params(value), `parameters differ in ${key}`)
  }
 })
 test(`${name} localizes Mystery Box and recorded pull controls`, async () => {
  const translated = flatten(await locale(name))
  for (const path of Object.keys(english).filter(key => /^(mysteryBox|recordedPulls)\./.test(key))) {
   assert.equal(typeof translated[path], 'string', `missing ${path}`)
   assert.notEqual(translated[path], english[path], `untranslated ${path}`)
   if (path !== 'recordedPulls.stars') assert.match(translated[path], script, `untranslated ${path}`)
   assert.deepEqual(params(translated[path]), params(english[path]))
  }
 })
}
for(const name of ['zh-CN','zh-TW']) {
 test(`${name} has every English message and matching interpolation parameters`,async()=>{
  const translated=flatten(await locale(name))
  for(const [key,value] of Object.entries(english)) {
   assert.equal(typeof translated[key],'string',`missing ${key}`)
   assert.deepEqual(params(translated[key]),params(value),`parameters differ in ${key}`)
   // Publisher brand names remain unchanged in every language.
   if(key==='window.title') assert.equal(translated[key],'Elmo Tracker')
   else if(key==='server.us') assert.equal(translated[key],'Darkwinter')
   else assert.match(translated[key],/[\u3400-\u9fff]/,`untranslated ${key}`)
  }
 })
}

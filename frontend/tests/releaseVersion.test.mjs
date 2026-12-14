import test from 'node:test'
import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import {compileScript, parse} from '@vue/compiler-sfc'
import * as Vue from 'vue'
import ts from 'typescript'

const read = path => readFileSync(new URL(path, import.meta.url), 'utf8')
const transpile = source => ts.transpileModule(source, {
  compilerOptions: {target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.ESNext}
}).outputText
const importSource = source => import(`data:text/javascript;base64,${Buffer.from(source).toString('base64')}`)
const helpers = await importSource(transpile(read('../src/utils/releaseVersion.ts')))
const messages = (await importSource(transpile(read('../src/i18n/en.ts')))).default
const repository = 'https://github.com/Owner/Tracker'

for (const [current, latest, expected] of [
  ['0.2.9', 'v0.2.10', 'v0.2.10'],
  ['0.2.10', '0.2.9', ''],
  ['0.2.9', '0.2.9', ''],
  ['v0.2.9+old', '0.2.9+new', ''],
  ['0.2.9-rc.1', '0.2.9', '0.2.9'],
  ['0.2.9', '0.2.10-rc.1', ''],
  ['0.2.9', '0.02.10', ''],
  ['0.2.9', '0.2.10\n', ''],
  ['0.2.9', '', ''],
  ['dev', '0.2.10', ''],
  ['0.2.9007199254740992', '0.2.9007199254740993', '0.2.9007199254740993']
]) {
  test(`stable precedence for ${JSON.stringify(current)} and ${JSON.stringify(latest)}`, () => {
    assert.equal(helpers.newerStableRelease(current, latest), expected)
  })
}

test('Releases URL accepts only a configured GitHub repository', () => {
  assert.equal(helpers.releasesPage(`${repository}/`), `${repository}/releases`)
  for (const invalid of ['', `${repository}/releases/latest`, `${repository}?x=1`, `${repository}\n`, 'http://github.com/Owner/Tracker', 'https://evil.example/Owner/Tracker', 'https://github.com/Owner/..']) {
    assert.equal(helpers.releasesPage(invalid), '')
  }
})

const {descriptor} = parse(read('../src/components/ButtonVersion.vue'))
const compiled = transpile(compileScript(descriptor, {id: 'release-test', inlineTemplate: true}).content)
const loadComponent = new Function('Vue', 'bindings', 'helpers', 'repository', compiled
  .replace(/^import (\{[^}]+\}) from ['"]vue['"];?$/gm, (_, names) => `const ${names.replace(/ as /g, ': ')} = Vue`)
  .replace(/^import (\{[^}]+\}) from ['"].*wailsjs\/[^'"]+['"];?$/gm, 'const $1 = bindings')
  .replace('export default', 'return'))

const loadReleaseStatus = new Function('Vue', 'bindings', 'helpers', 'repository',
  transpile(read('../src/utils/useReleaseStatus.ts'))
    .replace(/^import (\{[^}]+\}) from ['"]vue['"];?$/gm, 'const $1 = Vue')
    .replace(/^import (\{[^}]+\}) from ['"].*wailsjs\/[^'"]+['"];?$/gm, 'const $1 = bindings')
    .replace(/^import (\{[^}]+\}) from ['"]\.\/releaseVersion['"];?$/gm, 'const $1 = helpers')
    .replace('import.meta.env.VITE_REPOSITORY_URL', 'repository')
    .replace('export function', 'return function'))

function mountVersion({configured = repository, installed = '0.2.9', check}) {
  const nodes = []
  const opened = []
  const renderer = Vue.createRenderer({
    createElement: tag => {
      const node = {tag, props: {}}
      nodes.push(node)
      return node
    },
    createText: text => ({text}),
    createComment: text => ({text}),
    setText: (node, text) => { node.text = text },
    setElementText: (node, text) => { node.text = text },
    patchProp: (node, prop, _before, value) => { node.props[prop] = value },
    insert: (node, parent) => { node.parent = parent },
    remove: node => { node.parent = null },
    parentNode: node => node.parent,
    nextSibling: () => null
  })
  const bindings = {
    GetVersion: async () => installed,
    GetLatestVersion: check,
    BrowserOpenURL: url => opened.push(url)
  }
  const useReleaseStatus = loadReleaseStatus(Vue, bindings, helpers, configured)
  const component = loadComponent(Vue, bindings)
  const app = renderer.createApp({
    setup() {
      const {version, update, releases} = useReleaseStatus()
      return () => Vue.h(component, {version: version.value, update: update.value, releases})
    }
  })
  app.config.globalProperties.$t = (key, values = {}) => messages.release[key.split('.')[1]]
    .replace('{version}', values.version)
  app.mount({})
  return {nodes, opened}
}

const settle = () => new Promise(resolve => setImmediate(resolve))

test('About offers Releases while checking, then promotes the same button for a newer stable release', async () => {
  let checks = 0
  let release
  const {nodes, opened} = mountVersion({check: () => {
    checks++
    return new Promise(resolve => { release = resolve })
  }})
  await settle()
  const button = nodes.find(node => node.tag === 'button')
  assert.equal(button.props.type, 'button')
  assert.equal(button.props.class, 'release-control')
  assert.ok(nodes.some(node => node.props.title === 'Current version 0.2.9'))
  button.props.onClick()
  release('0.2.10')
  await settle()
  assert.match(button.props.class, /update-available/)
  assert.equal(button.props['aria-label'], 'Update available: 0.2.10. Open Releases')
  button.props.onClick()
  assert.deepEqual(opened, [`${repository}/releases`, `${repository}/releases`])
  assert.equal(checks, 1)
})

test('older, equal, invalid, and offline results leave the neutral Releases control', async () => {
  for (const check of [async () => '0.2.8', async () => '0.2.9', async () => '0.2.10-rc.1', async () => { throw new Error('offline') }]) {
    const {nodes} = mountVersion({check})
    await settle()
    const button = nodes.find(node => node.tag === 'button')
    assert.equal(button.props.class, 'release-control')
    assert.equal(button.props['aria-label'], undefined)
  }
})

test('unconfigured and dev headers skip the update request', async () => {
  let checks = 0
  const check = async () => { checks++; return '0.2.10' }
  const local = mountVersion({configured: '', check})
  const dev = mountVersion({installed: 'dev', check})
  await settle()
  assert.equal(checks, 0)
  assert.ok(local.nodes.some(node => node.props.title === 'Current version 0.2.9'))
  assert.ok(!local.nodes.some(node => node.tag === 'button'))
  assert.equal(dev.nodes.find(node => node.tag === 'button').props.class, 'release-control')
})

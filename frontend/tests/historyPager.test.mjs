import assert from 'node:assert/strict'
import {readFileSync} from 'node:fs'
import test from 'node:test'
import {compileScript, parse} from '@vue/compiler-sfc'
import {renderToString} from '@vue/server-renderer'
import ts from 'typescript'
import * as Vue from 'vue'
import {historyPagerMessages} from '../src/i18n/historyPager.ts'

const filename = 'HistoryPager.vue'
const {descriptor} = parse(readFileSync(new URL(`../src/components/${filename}`, import.meta.url), 'utf8'), {filename})
const {content} = compileScript(descriptor, {id: 'history-pager', inlineTemplate: true})
const {outputText} = ts.transpileModule(content, {
  compilerOptions: {module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022},
})

function loadPager(locale = 'en', runtime = Vue) {
  const modules = {
    vue: runtime,
    'vue-i18n': {useI18n: () => ({locale: Vue.ref(locale)})},
    '../i18n/historyPager': {historyPagerMessages},
  }
  const exports = {}
  new Function('require', 'exports', outputText)(name => modules[name], exports)
  return exports.default
}

const render = (props, locale) => renderToString(Vue.createSSRApp(loadPager(locale), {
  page: 1, pageSize: 25, total: 25, busy: false, ...props,
}))
const numberedLinks = html => [...html.matchAll(/aria-label="Page (\d+)"/g)].map(match => Number(match[1]))

test('one-page history still offers all size choices with a localized landmark', async () => {
  assert.deepEqual(Object.keys(historyPagerMessages), ['en', 'ja', 'kr', 'zh-CN', 'zh-TW'])
  for (const [locale, messages] of Object.entries(historyPagerMessages)) {
    const html = await render({bottom: true, pageSize: 50, total: 0}, locale)
    assert.ok(html.includes(`aria-label="${messages.bottom}"`))
    assert.ok(html.includes(`<span>${messages.size}</span>`))
    assert.ok(html.includes(messages.status.replace('{page}', '1').replace('{pages}', '1')))
    assert.deepEqual([...html.matchAll(/<option value="(\d+)"/g)].map(match => Number(match[1])), [25, 50, 100, 200])
    assert.match(html, /<select value="50">/)
    assert.doesNotMatch(html, /<button/)
  }
})

test('small and large histories render bounded page links, current page, and jump controls', async () => {
  const small = await render({page: 1, total: 175})
  assert.deepEqual(numberedLinks(small), [1, 2, 3, 4, 5, 6, 7])
  assert.match(small, /aria-label="Previous page" aria-disabled="true"/)
  assert.match(small, /aria-label="Page 1" aria-current="page"/)
  assert.match(small, /class="pager-jump pager-jump-compact"/)
  assert.doesNotMatch(small, /pager-ellipsis/)

  for (const [page, expected, ellipses] of [
    [1, [1, 2, 3, 4, 5, 20], 1], [10, [1, 9, 10, 11, 20], 2], [20, [1, 16, 17, 18, 19, 20], 1],
  ]) {
    const html = await render({page, total: 500})
    assert.deepEqual(numberedLinks(html), expected)
    assert.equal([...html.matchAll(/class="pager-ellipsis" aria-hidden="true"/g)].length, ellipses)
    assert.match(html, new RegExp(`aria-label="Page ${page}" aria-current="page"`))
    assert.match(html, /type="number" inputmode="numeric" min="1" max="20" step="1" required aria-label="Page number"/)
    assert.doesNotMatch(html, /pager-jump-compact/)
    if (page === 20) assert.match(html, /aria-label="Next page" aria-disabled="true"/)
  }
})

test('pager emits only valid numeric requests and follows parent state changes', async t => {
  const Pager = loadPager('en', {...Vue, vModelText: {}})
  const props = Vue.reactive({page: 10, pageSize: 25, total: 500, busy: false})
  const requests = []
  const root = {children: []}
  const node = (tag, text) => ({tag, text, props: {}, children: []})
  function remove(child) {
    if (!child.parent) return
    const siblings = child.parent.children
    siblings.splice(siblings.indexOf(child), 1)
    child.parent = null
  }
  const renderer = Vue.createRenderer({
    createElement: tag => node(tag), createText: text => node(null, text), createComment: text => node(null, text),
    setText: (child, text) => { child.text = text },
    setElementText: (child, text) => { child.text = text },
    patchProp: (child, name, _old, value) => { child.props[name] = value },
    insert(child, parent, anchor) {
      remove(child)
      parent.children.splice(anchor ? parent.children.indexOf(anchor) : parent.children.length, 0, child)
      child.parent = parent
    },
    remove, parentNode: child => child.parent,
    nextSibling: child => child.parent?.children[child.parent.children.indexOf(child) + 1] ?? null,
  })
  const app = renderer.createApp({setup: () => () => Vue.h(Pager, {
    ...props, onPage: value => requests.push(['page', value]), onSize: value => requests.push(['size', value]),
    onLoadMore: event => requests.push(['load-more', event]),
  })})
  app.mount(root)
  t.after(() => app.unmount())
  const descendants = parent => parent.children.flatMap(child => [child, ...descendants(child)])
  const find = (tag, label) => {
    const match = descendants(root).find(child => child.tag === tag && (!label || child.props['aria-label'] === label))
    assert.ok(match, `${tag} ${label ?? ''}`)
    return match
  }
  const click = label => find('button', label).props.onClick()
  const size = value => find('select').props.onChange({currentTarget: {value}})
  const submitJump = () => find('form').props.onSubmit({preventDefault() {}})
  const jump = value => {
    find('input').props['onUpdate:modelValue'](value)
    submitJump()
  }

  click('Previous page')
  click('Next page')
  click('Page 20')
  click('Page 10')
  size('100')
  size('25')
  size('75')
  for (const value of ['', 0, 1.5, 21, 'invalid', 18]) jump(value)
  assert.deepEqual(requests, [['page', 9], ['page', 11], ['page', 20], ['size', 100], ['page', 18]])
  assert.equal(find('span').text, 'Page 10 of 20')

  props.busy = true
  await Vue.nextTick()
  assert.equal(find('nav').props['aria-busy'], true)
  assert.equal(find('select').props.disabled, true)
  assert.equal(find('input').props.readonly, true)
  assert.equal(find('button', 'Next page').props['aria-disabled'], true)
  click('Next page')
  size('200')
  jump(3)
  assert.equal(requests.length, 5)

  Object.assign(props, {busy: false, page: 2, pageSize: 100})
  await Vue.nextTick()
  assert.equal(find('select').props.value, 100)
  assert.equal(find('button', 'Page 2').props['aria-current'], 'page')
  assert.equal(find('span').text, 'Page 2 of 5')
  submitJump()
  assert.equal(requests.length, 5)

  const more = () => descendants(root).find(child => child.props.class === 'pager-load-more')
  props.canLoadMore = true
  await Vue.nextTick()
  assert.equal(more(), undefined)
  props.bottom = true
  await Vue.nextTick()
  assert.equal(more().text, 'Load more')
  const event = {detail: 0}
  more().props.onClick(event)
  assert.deepEqual(requests.at(-1), ['load-more', event])
  props.busy = true
  await Vue.nextTick()
  more().props.onClick(event)
  assert.equal(requests.length, 6)
  Object.assign(props, {busy: false, appendFailed: true})
  await Vue.nextTick()
  assert.equal(more().text, 'Retry loading more')
  assert.ok(descendants(root).some(child => child.text === 'Could not load more records.'))
  props.canLoadMore = false
  await Vue.nextTick()
  assert.equal(more(), undefined)
})

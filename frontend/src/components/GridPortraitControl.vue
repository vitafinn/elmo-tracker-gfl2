<script setup lang="ts">
import {computed, onScopeDispose, ref, useId} from 'vue'
import {useI18n} from 'vue-i18n'
import {appearancePreviewMessages} from '../i18n/appearancePreview'
import {useThemeStore} from '../store/themeStore'
import GridPortraitFields from './GridPortraitFields.vue'

const theme = useThemeStore()
const {locale} = useI18n()
const labels = computed(() => appearancePreviewMessages[locale.value] ?? appearancePreviewMessages.en)
const id = useId()
const trigger = ref<HTMLButtonElement>()
const panel = ref<HTMLDivElement>()
const open = ref(false)

// Use the top layer to escape the history scroll container. Keep the artwork in view
// by opening above the toolbar when there is room.
function place() {
  const box = panel.value
  const anchor = trigger.value?.getBoundingClientRect()
  if (!box || !anchor) return
  const gap = 8
  const {width, height} = box.getBoundingClientRect()
  const left = Math.max(gap, Math.min(anchor.right - width, window.innerWidth - width - gap))
  const above = anchor.top - height - gap
  const top = above >= gap ? above : Math.min(anchor.bottom + gap, window.innerHeight - height - gap)
  box.style.left = `${left}px`
  box.style.top = `${Math.max(gap, top)}px`
}
let visibility: IntersectionObserver | undefined
function stopTracking() {
  visibility?.disconnect()
  window.removeEventListener('scroll', place, true)
  window.removeEventListener('resize', place)
}
function onToggle() {
  stopTracking()
  open.value = Boolean(panel.value?.matches(':popover-open'))
  if (!open.value || !trigger.value) return
  visibility ??= new IntersectionObserver(entries => {
    if (!entries[entries.length - 1].isIntersecting) panel.value?.hidePopover()
  })
  visibility.observe(trigger.value)
  place()
  window.addEventListener('scroll', place, true)
  window.addEventListener('resize', place)
  panel.value?.querySelector('input')?.focus({preventScroll: true})
}
function onFocusOut(event: FocusEvent) {
  const next = event.relatedTarget
  if (next instanceof Node && next !== trigger.value && !panel.value?.contains(next)) panel.value?.hidePopover()
}
function dismiss() {
  panel.value?.hidePopover()
  trigger.value?.focus({preventScroll: true})
}
onScopeDispose(stopTracking)
</script>

<template>
  <button ref="trigger" type="button" class="grid-portrait-toggle" :popovertarget="id"
    :aria-label="`${labels.portraits}, ${theme.portraitSize} px`" :title="labels.portraits"
    :aria-expanded="open" :aria-controls="id" @focusout="onFocusOut" @keydown.esc.stop="dismiss">
    {{ theme.portraitSize }} px
    <svg width="13" height="13" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.7" aria-hidden="true"><path d="m3 6 5 5 5-5"/></svg>
  </button>
  <div :id="id" ref="panel" popover="auto" role="group" :aria-label="labels.portraits" class="grid-portrait-panel"
    @toggle="onToggle" @focusout="onFocusOut" @keydown.esc.stop.prevent="dismiss">
    <GridPortraitFields :size="theme.portraitSize" :names="theme.showPortraitNames"
      @update:size="theme.setPortraitSize" @update:names="theme.setPortraitNames"/>
  </div>
</template>

<style scoped>
.grid-portrait-toggle {
  display:inline-flex; align-items:center; justify-content:center; gap:.4em; flex:none;
  min-block-size:44px; min-inline-size:5.6em; padding-inline:.65em;
  border:1px solid var(--ui-control-border); border-radius:9px; background:var(--ui-input);
  font-size:.9em; font-variant-numeric:tabular-nums; white-space:nowrap; color:var(--ui-text); cursor:pointer;
}
.grid-portrait-toggle:is(:hover,[aria-expanded=true]) { background:var(--ui-selected); border-color:var(--ui-action) }
.grid-portrait-panel {
  position:fixed; inset:auto; margin:0; inline-size:min(17rem,100vw - 16px); max-block-size:calc(100vh - 16px);
  padding:1rem; border-radius:10px; border:1px solid var(--ui-control-border);
  background:var(--ui-surface); color:var(--ui-text); box-shadow:0 6px 18px rgb(0 0 0 / .18);
}
</style>

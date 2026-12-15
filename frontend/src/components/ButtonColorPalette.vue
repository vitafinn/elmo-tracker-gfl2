<script setup lang="ts">
import {computed, ref} from 'vue'
import {useI18n} from 'vue-i18n'
import {CopyDocument} from '@element-plus/icons-vue'
import {appearancePreviewMessages} from '../i18n/appearancePreview'
import {reviewButtonsMessages} from '../i18n/reviewButtons'
import {
  accentModes, appearanceModes, defaultAppearance, defaultFrame, defaultPortraitSize, defaultReviewButtons,
  defaultShowPortraitNames, reviewButtonModes, useThemeStore,
} from '../store/themeStore'
import {readPreference} from '../utils/workspacePreferences'
import GridPortraitFields from './GridPortraitFields.vue'
import PullTiming from './PullTiming.vue'
import RewardIcon, {hasBundledRewardArtwork} from './RewardIcon.vue'

const theme = useThemeStore()
const {t, locale} = useI18n()
const labels = computed(() => appearancePreviewMessages[locale.value] ?? appearancePreviewMessages.en)
const reviewLabels = computed(() => reviewButtonsMessages[locale.value] ?? reviewButtonsMessages.en)
const layouts = ['list', 'cards', 'grid'] as const

function savedAppearance() {
  return {
    mode: theme.appearance,
    size: theme.textSize,
    density: theme.density,
    accent: theme.accent,
    portraitSize: theme.portraitSize,
    showPortraitNames: theme.showPortraitNames,
    from: theme.gradientFrom,
    to: theme.gradientTo,
    customFrame: theme.customFrame,
    hideUnusedPools: theme.hideUnusedPools,
    reviewButtons: theme.reviewButtons,
  }
}

function savedPreview() {
  const layout = readPreference('workspace.historyLayout')
  return {
    layout: layouts.find(option => option === layout) ?? 'cards',
    detailed: readPreference('workspace.showMoreData') === 'true',
  }
}

const draft = ref(savedAppearance())
const preview = ref(savedPreview())
const notice = ref<'applied' | 'cancelled'>()
const showPortraitNames = computed(() => !hasBundledRewardArtwork || draft.value.showPortraitNames)
const previewStyle = computed(() => ({
  '--text-scale': draft.value.size === 'large' ? 1.15 : 1,
  '--sample-portrait-size': `${hasBundledRewardArtwork ? draft.value.portraitSize : defaultPortraitSize}px`,
  '--sample-frame-from': draft.value.customFrame ? draft.value.from : 'var(--ui-nav)',
  '--sample-frame-to': draft.value.customFrame ? draft.value.to : 'var(--ui-bg)',
}))

const samples = [
  {id: 1021, count: 62, outcome: 'guaranteed', date: '2025-05-09T18:32:00Z'},
  {id: 1025, count: 9, outcome: 'loss', date: '2025-04-28T09:15:00Z'},
  {id: 1027, count: 68, outcome: 'win', date: '2025-04-16T12:45:00Z'},
] as const
const language = computed(() => locale.value === 'kr' ? 'ko' : locale.value)
const dateFormat = computed(() => new Intl.DateTimeFormat(language.value, {dateStyle: 'medium', timeZone: 'UTC'}))
const timeFormat = computed(() => new Intl.DateTimeFormat(language.value, {timeStyle: 'medium', timeZone: 'UTC'}))
const rows = computed(() => samples.map((sample, index) => {
  const date = new Date(sample.date)
  return {...sample, name: labels.value.portraitNames[index], day: dateFormat.value.format(date), time: timeFormat.value.format(date)}
}))

function resetFrame() {
  draft.value.from = defaultFrame
  draft.value.to = defaultFrame
  draft.value.customFrame = false
  notice.value = undefined
}

function restoreDefaults() {
  Object.assign(draft.value, {
    mode: defaultAppearance, size: 'comfortable', density: 'comfortable', accent: 'preset',
    hideUnusedPools: true, reviewButtons: defaultReviewButtons,
  })
  if (hasBundledRewardArtwork) {
    draft.value.portraitSize = defaultPortraitSize
    draft.value.showPortraitNames = defaultShowPortraitNames
  }
  resetFrame()
}

function cancel() {
  draft.value = savedAppearance()
  preview.value = savedPreview()
  notice.value = 'cancelled'
}

function apply() {
  const options = draft.value
  theme.updateAppearance(options.mode, options.size, options.density, options.accent,
    hasBundledRewardArtwork ? options.portraitSize : undefined,
    hasBundledRewardArtwork ? options.showPortraitNames : undefined,
    options.reviewButtons)
  if (options.customFrame) theme.updateTheme(options.from, options.to)
  else theme.resetFrame()
  theme.updateHideUnusedPools(options.hideUnusedPools)
  notice.value = 'applied'
}
</script>

<template>
  <div class="appearance-editor" @input="notice = undefined" @change="notice = undefined">
    <fieldset class="appearance-section">
      <legend>{{ t('appearance.palette') }}</legend>
      <div class="appearance-presets">
        <label v-for="(option, index) in appearanceModes" :key="option" class="appearance-choice">
          <span class="appearance-swatches" :data-appearance="option" aria-hidden="true"><i></i><i></i><i></i><i></i></span>
          <input v-model="draft.mode" type="radio" name="appearance-mode" :value="option">
          <span>{{ labels.presets[index] }}</span>
        </label>
      </div>
    </fieldset>

    <fieldset class="appearance-section">
      <legend>{{ labels.display }}</legend>
      <div class="appearance-display-controls">
        <label class="appearance-select">
          <span>{{ labels.accent }}</span>
          <select v-model="draft.accent">
            <option v-for="(option, index) in accentModes" :key="option" :value="option">{{ labels.accents[index] }}</option>
          </select>
        </label>
        <label class="appearance-select">
          <span>{{ labels.density }}</span>
          <select v-model="draft.density" data-appearance-density>
            <option value="comfortable">{{ labels.comfortable }}</option>
            <option value="compact">{{ labels.compact }}</option>
          </select>
        </label>
        <label class="appearance-select">
          <span>{{ t('appearance.text') }}</span>
          <select v-model="draft.size">
            <option value="comfortable">{{ t('appearance.comfortable') }}</option>
            <option value="large">{{ t('appearance.large') }}</option>
          </select>
        </label>
        <label class="appearance-select">
          <span>{{ reviewLabels.label }}</span>
          <select v-model="draft.reviewButtons" data-appearance-review-buttons>
            <option v-for="option in reviewButtonModes" :key="option" :value="option">{{ reviewLabels[option] }}</option>
          </select>
        </label>
      </div>
    </fieldset>

    <section class="appearance-history-preview" aria-labelledby="appearance-preview-heading">
      <h3 id="appearance-preview-heading">{{ labels.preview }}</h3>
      <div class="preview-controls">
        <fieldset class="preview-layout-options">
          <legend class="sr-only">{{ labels.previewLayout }}</legend>
          <div class="preview-layout-choices">
            <label v-for="layout in layouts" :key="layout" class="appearance-choice">
              <input v-model="preview.layout" type="radio" name="appearance-preview-layout" :value="layout">
              {{ t(`historyLayout.${layout}`) }}
            </label>
          </div>
        </fieldset>
        <label class="appearance-check">
          <input v-model="preview.detailed" type="checkbox" data-preview-details>
          {{ labels.previewDetails }}
        </label>
      </div>

      <fieldset v-if="hasBundledRewardArtwork" class="appearance-section appearance-grid-options">
        <legend>{{ labels.portraits }}</legend>
        <GridPortraitFields v-model:size="draft.portraitSize" v-model:names="draft.showPortraitNames"
          @update:size="preview.layout = 'grid'" @update:names="preview.layout = 'grid'"/>
        <p class="appearance-note">{{ labels.portraitHelp }}</p>
      </fieldset>

      <div class="preview-history" :data-preview-layout="preview.layout" :data-preview-detailed="preview.detailed"
        :data-appearance="draft.mode" :data-accent="draft.accent" :data-density="draft.density" :style="previewStyle">
        <div v-if="preview.layout === 'list'" class="preview-list-scroll" tabindex="0" role="region"
          :aria-label="t('historyLayout.list')">
          <table class="preview-list">
            <thead>
              <tr>
                <th scope="col">{{ t('recordedPulls.reward') }}</th>
                <th scope="col">{{ t('luck.timing') }} <small>{{ t('historyLayout.cap', {count: 80}) }}</small></th>
                <th scope="col">{{ t('recordedPulls.date') }}</th>
                <th scope="col">{{ t('historyFilters.outcome') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in rows" :key="row.id">
                <td>
                  <div class="preview-list-reward">
                    <RewardIcon :item-id="row.id" :item-type="10"/>
                    <div>
                      <div class="preview-name-line">
                        <strong>{{ row.name }}</strong>
                        <span v-if="preview.detailed" class="preview-copy" role="img" :aria-label="t('historyFilters.copyName', {name: row.name})">
                          <CopyDocument aria-hidden="true"/>
                        </span>
                      </div>
                      <small v-if="preview.detailed" class="preview-metadata">{{ t('recordedPulls.itemId', {id: row.id}) }}</small>
                    </div>
                  </div>
                </td>
                <td>
                  <div class="preview-timing">
                    <PullTiming :pool-type="3" :count="row.count" show-count shared-cap
                      :presentation="draft.density === 'compact' ? 'inline' : undefined"/>
                  </div>
                </td>
                <td><time class="preview-date" :datetime="row.date">{{ row.day }}<template v-if="preview.detailed"> · {{ row.time }}</template></time></td>
                <td><span class="preview-outcome" :data-outcome="row.outcome">{{ t(`historyLayout.outcomes.${row.outcome}`) }}</span></td>
              </tr>
            </tbody>
          </table>
        </div>

        <ul v-else class="preview-tiles" :class="preview.layout === 'grid' ? 'preview-grid' : 'preview-cards'" role="list">
          <li v-for="row in rows" :key="row.id" class="preview-entry">
            <div class="preview-art" :class="{'preview-art-grid': preview.layout === 'grid'}">
              <RewardIcon :item-id="row.id" :item-type="10"/>
              <template v-if="preview.layout === 'grid'">
                <span class="preview-art-fallback">{{ row.name }}</span>
                <span class="preview-grid-count" :title="t('guide.pulls', {count: row.count})">
                  <PullTiming :pool-type="3" :count="row.count" presentation="tile"/>
                  <span class="sr-only"> {{ t('luck.timing') }}</span>
                </span>
              </template>
            </div>
            <div class="preview-entry-body">
              <div class="preview-entry-header">
                <div class="preview-name-line" :class="{'preview-name-hidden': preview.layout === 'grid' && !showPortraitNames}">
                  <small v-if="preview.layout === 'grid' && preview.detailed && !showPortraitNames" class="preview-metadata">{{ t('recordedPulls.itemId', {id: row.id}) }}</small>
                  <strong v-else>{{ row.name }}</strong>
                  <span v-if="preview.detailed" class="preview-copy" role="img" :aria-label="t('historyFilters.copyName', {name: row.name})">
                    <CopyDocument aria-hidden="true"/>
                  </span>
                </div>
                <time v-if="preview.layout === 'cards'" class="preview-date" :datetime="row.date">{{ row.day }}</time>
              </div>
              <div v-if="preview.layout === 'cards'" class="preview-timing">
                <PullTiming :pool-type="3" :count="row.count" show-count presentation="card"/>
              </div>
              <div class="preview-result">
                <span class="preview-outcome" :data-outcome="row.outcome">{{ t(`historyLayout.outcomes.${row.outcome}`) }}</span>
                <time v-if="preview.layout === 'grid' && preview.detailed" class="preview-date" :datetime="row.date">
                  {{ row.day }} · {{ row.time }}
                </time>
              </div>
              <small v-if="preview.detailed && (preview.layout !== 'grid' || showPortraitNames)" class="preview-metadata">
                {{ t('recordedPulls.itemId', {id: row.id}) }}<template v-if="preview.layout === 'cards'"> · {{ row.time }}</template>
              </small>
            </div>
          </li>
        </ul>
      </div>
    </section>

    <fieldset class="appearance-section">
      <legend>{{ t('appearance.poolNavigation') }}</legend>
      <label class="appearance-check">
        <input v-model="draft.hideUnusedPools" type="checkbox" aria-describedby="appearance-pools-help">
        {{ t('appearance.hideUnusedPools') }}
      </label>
      <p id="appearance-pools-help" class="appearance-note">{{ t('appearance.hideUnusedPoolsHelp') }}</p>
    </fieldset>
    <details class="appearance-frame">
      <summary>{{ t('appearance.frame') }}</summary>
      <p class="appearance-note">{{ t('appearance.frameHelp') }}</p>
      <div class="appearance-frame-colors">
        <label>{{ t('theme.from') }}<input v-model="draft.from" type="color" @input="draft.customFrame = true"></label>
        <label>{{ t('theme.to') }}<input v-model="draft.to" type="color" @input="draft.customFrame = true"></label>
        <button type="button" class="text-link" @click="resetFrame">{{ t('appearance.resetFrame') }}</button>
      </div>
    </details>
    <div class="appearance-footer">
      <button type="button" class="action-button" data-appearance-action="defaults" @click="restoreDefaults">{{ labels.reset }}</button>
      <div class="appearance-commit">
        <button type="button" class="action-button" data-appearance-action="cancel" @click="cancel">{{ t('theme.cancel') }}</button>
        <button type="button" class="action-button primary-action" data-appearance-action="apply" @click="apply">{{ t('theme.apply') }}</button>
      </div>
      <p role="status" class="appearance-note appearance-status">{{ notice ? labels[notice] : '' }}</p>
    </div>
  </div>
</template>

<style scoped>
.appearance-editor, .appearance-section, .appearance-history-preview {display:grid;gap:12px;min-inline-size:0;}
.appearance-editor {gap:18px;}
.appearance-section, .preview-layout-options {padding:0;border:0;margin:0;min-inline-size:0;}
.appearance-section legend, .appearance-history-preview h3, .appearance-frame summary {font-weight:650;color:var(--ui-text);}
.appearance-section legend {margin-block-end:6px;}
.appearance-history-preview h3 {margin:0;font-size:1em;}
.appearance-history-preview {padding-block:14px;border-block:1px solid var(--ui-border);}
.appearance-presets, .appearance-display-controls {display:grid;gap:8px;}
.appearance-presets {grid-template-columns:repeat(auto-fit,minmax(min(100%,7rem),1fr));}
.appearance-display-controls {grid-template-columns:repeat(auto-fit,minmax(min(100%,9rem),1fr));}
.appearance-choice {display:flex;flex-wrap:wrap;align-items:center;gap:6px;padding:6px 8px;min-inline-size:0;border:1px solid var(--ui-control-border);border-radius:6px;cursor:pointer;overflow-wrap:anywhere;}
.appearance-choice:has(input:checked) {background:var(--ui-selected);border-color:var(--ui-action);}
.appearance-choice:has(input:focus-visible) {outline:2px solid var(--ui-focus);outline-offset:2px;}
.appearance-choice input {margin:0;}
.appearance-swatches {flex:1 0 100%;display:grid;grid-template-columns:2fr 2fr 1fr 1fr;block-size:14px;overflow:hidden;border-radius:4px;border:1px solid var(--ui-control-border);}
.appearance-swatches i {background:var(--ui-bg);}
.appearance-swatches i:nth-child(2) {background:var(--ui-raised);}
.appearance-swatches i:nth-child(3) {background:var(--ui-action);}
.appearance-swatches i:nth-child(4) {background:var(--ui-text);}
.appearance-select {display:grid;gap:4px;min-inline-size:0;}
.appearance-select select {inline-size:100%;min-block-size:38px;padding:5px 8px;border:1px solid var(--ui-control-border);border-radius:6px;background:var(--ui-input);color:var(--ui-text);}
.appearance-note {margin:0;font-size:.88em;color:var(--ui-muted);overflow-wrap:anywhere;}
.appearance-check {display:flex;align-items:center;gap:8px;min-block-size:32px;cursor:pointer;}
.appearance-check input {inline-size:16px;block-size:16px;flex:none;}
.preview-controls, .preview-layout-choices, .appearance-footer, .appearance-commit, .appearance-frame-colors {display:flex;flex-wrap:wrap;align-items:center;gap:8px;}
.preview-controls, .appearance-footer {justify-content:space-between;}
.appearance-grid-options {gap:6px;}
.appearance-grid-options :deep(.appearance-portrait-controls) {display:grid;grid-template-columns:repeat(auto-fit,minmax(min(100%,11rem),1fr));gap:6px 16px;align-items:center;}
.appearance-grid-options :deep(input[type=range]) {inline-size:100%;min-block-size:28px;accent-color:var(--ui-action);}
.appearance-frame summary {cursor:pointer;}
.appearance-frame[open] .appearance-note {margin-block:6px;}
.appearance-frame-colors label {display:flex;align-items:center;gap:6px;}
.appearance-status {flex-basis:100%;min-block-size:1.4em;}
.preview-history {
  --preview-gap:8px;
  --preview-padding:8px;
  --preview-art-size:36px;
  min-inline-size:0;
  padding:8px;
  border:1px solid var(--ui-border);
  border-block-start:2px solid var(--ui-action);
  border-radius:8px;
  background:linear-gradient(var(--sample-frame-from), var(--sample-frame-to));
  color:var(--ui-text);
  font-size:calc(13px * var(--text-scale));
  line-height:1.35;
}
.preview-history[data-density=compact] {--preview-gap:4px;--preview-padding:5px;--preview-art-size:32px;}
.preview-history :is(strong, small, time) {overflow-wrap:anywhere;}
.preview-list-scroll {overflow-x:auto;border-radius:5px;background:var(--ui-surface);}
.preview-list-scroll:focus-visible {outline:2px solid var(--ui-focus);outline-offset:2px;}
.preview-list {inline-size:100%;min-inline-size:25em;border-collapse:collapse;}
.preview-list :is(td, th) {padding:var(--preview-padding);text-align:start;vertical-align:middle;border-block-end:1px solid var(--ui-border);}
.preview-list tbody tr:last-child td {border-block-end:0;}
.preview-list th, .preview-list th small {color:var(--ui-muted);}
.preview-list th small {display:block;font-weight:400;}
.preview-list-reward, .preview-name-line, .preview-timing, .preview-result {display:flex;align-items:center;gap:4px 8px;min-inline-size:0;}
.preview-timing, .preview-result {flex-wrap:wrap;}
.preview-list-reward :deep(.reward-icon), .preview-art :deep(.reward-icon) {margin:0;inline-size:var(--preview-art-size);block-size:var(--preview-art-size);}
.preview-copy {display:inline-flex;flex:none;color:var(--ui-action);}
.preview-copy svg {inline-size:1.1em;block-size:1.1em;}
.preview-outcome {font-weight:650;overflow-wrap:anywhere;}
.preview-outcome[data-outcome=win] {color:var(--ui-success);}
.preview-outcome[data-outcome=loss] {color:var(--ui-loss);}
.preview-outcome[data-outcome=guaranteed] {color:var(--ui-warning);}
.preview-date, .preview-metadata {color:var(--ui-muted);}
.preview-metadata {display:block;font-size:.86em;}
.preview-tiles {display:grid;gap:var(--preview-gap);margin:0;padding:0;list-style:none;}
.preview-cards {grid-template-columns:repeat(auto-fill,minmax(min(100%,20rem),1fr));}
.preview-history[data-density=compact] .preview-cards {grid-template-columns:repeat(auto-fill,minmax(min(100%,18rem),1fr));}
.preview-grid {grid-template-columns:repeat(auto-fill,minmax(min(100%,max(5.25rem,calc(var(--sample-portrait-size) + 16px))),1fr));}
.preview-history[data-preview-detailed=true] .preview-grid {grid-template-columns:repeat(auto-fill,minmax(min(100%,max(10rem,calc(var(--sample-portrait-size) + 20px))),1fr));}
.preview-entry {display:grid;gap:var(--preview-gap);min-inline-size:0;padding:var(--preview-padding);border:1px solid var(--ui-border);border-radius:6px;background:var(--ui-surface);}
.preview-cards .preview-entry {grid-template-columns:auto minmax(0,1fr);align-items:center;container-type:inline-size;}
.preview-cards .preview-art :deep(.reward-icon) {inline-size:min(96px,27cqi);block-size:auto;aspect-ratio:1;}
.preview-history[data-density=compact] .preview-cards .preview-art :deep(.reward-icon) {inline-size:min(72px,25cqi);}
.preview-cards .preview-art:not(:has(.reward-icon)) {display:none;}
.preview-cards .preview-art:not(:has(.reward-icon)) + .preview-entry-body {grid-column:1 / -1;}
.preview-entry-body {display:grid;align-content:start;gap:4px;min-inline-size:0;}
.preview-cards .preview-entry-header {display:flex;flex-wrap:wrap;align-items:baseline;justify-content:space-between;gap:2px 8px;}
.preview-grid .preview-entry {align-content:start;justify-items:center;text-align:center;}
.preview-grid .preview-entry-body {inline-size:100%;}
.preview-grid :is(.preview-name-line,.preview-result) {justify-content:center;}
.preview-grid .preview-name-line {gap:4px;}
.preview-grid .preview-result {gap:2px 6px;}
.preview-grid .preview-date {flex:1 1 100%;border-top:1px solid var(--ui-border);padding-top:.35rem;}
.preview-grid .preview-date {font-size:.9em;}
.preview-art-grid {position:relative;display:grid;place-items:center;inline-size:var(--sample-portrait-size);max-inline-size:100%;aspect-ratio:1;}
.preview-art-grid :deep(.reward-icon) {position:absolute;inset:0;inline-size:100%;block-size:100%;}
.preview-art-grid:has(.reward-icon) .preview-art-fallback {display:none;}
.preview-art-grid:not(:has(.reward-icon)) {aspect-ratio:auto;gap:2px;}
.preview-art-fallback {max-inline-size:100%;font-weight:650;overflow-wrap:anywhere;}
.preview-grid-count :deep(.timing-tile-count) {display:inline-block;padding:0 4px;border-radius:4px;background:var(--ui-input);}
.preview-art-grid:has(.reward-icon) .preview-grid-count {position:absolute;inset:auto 0 0 auto;}
.preview-art-grid:not(:has(.reward-icon)) + .preview-entry-body .preview-name-line strong {display:none;}
.preview-grid .preview-name-hidden strong {position:absolute;inline-size:1px;block-size:1px;padding:0;overflow:hidden;clip-path:inset(50%);white-space:nowrap;}
</style>

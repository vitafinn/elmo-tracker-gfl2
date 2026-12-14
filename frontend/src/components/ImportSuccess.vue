<script setup lang="ts">
import {computed, onMounted, ref, useId} from 'vue'
import {useI18n} from 'vue-i18n'
import {useImportStore} from '../store/importStore'
import {useCaptureSecurityStore} from '../store/captureSecurityStore'
import {importSuccessMessages} from '../i18n/importSuccess'

defineProps<{privateView?: boolean}>()

const flow = useImportStore()
const security = useCaptureSecurityStore()
const {t, locale} = useI18n({useScope: 'local', messages: importSuccessMessages})
const {t: appText, te} = useI18n({useScope: 'global'})
const heading = ref<HTMLElement | null>(null)
const panelId = useId()
const formatter = computed(() => new Intl.DateTimeFormat(locale.value === 'kr' ? 'ko' : locale.value, {dateStyle: 'medium'}))
const page = computed(() => flow.newPullPage)
const categoryName = (id: number) => {
  if (id === 0) return t('otherCategories')
  const key = `gacha.type.${id}`
  return te(key) ? appText(key) : appText('gacha.unknownType', {id})
}
const rewardName = (reward: {ItemID: string, Name: string}) => reward.Name || t('itemId', {id: reward.ItemID})
const rarity = (rank: number, category: number) => {
  if (category === 9 || category === 10) return t('noRarity')
  return rank ? appText('recordedPulls.stars', {count: rank}) : t('unknownRarity')
}

function changePage(direction: -1 | 1) {
  if (!page.value || flow.newPullsLoading) return
  if (direction === -1 && page.value.index === 0 || direction === 1 && !page.value.HasMore) return
  void flow.loadNewPulls(page.value.index + direction)
}

function view() {
  flow.visible = false
}

onMounted(() => heading.value?.focus({preventScroll: true}))
</script>

<template>
  <section class="sync-complete-content">
    <h2 ref="heading" tabindex="-1">{{ $t('syncSuccess.title') }}</h2>
    <span class="sync-complete-icon" aria-hidden="true">✓</span>
    <p class="sync-complete-result" role="status">{{ privateView ? (flow.importSuccess?.AddedCount ? t('count', {count: flow.importSuccess.AddedCount}) : t('empty')) : flow.result }}</p>
    <dl v-if="flow.importSuccess?.Categories?.length" class="import-breakdown">
      <div v-for="group in flow.importSuccess.Categories" :key="group.Category">
        <dt>{{ categoryName(group.Category) }}</dt>
        <dd>{{ t('count', {count: group.Count}) }}</dd>
        <dd v-if="group.FiveStars?.length">
          <strong>{{ t('fiveStars', {count: group.FiveStarCount}) }}</strong>
          {{ group.FiveStars.map(rewardName).join(', ') }}
          <span v-if="group.FiveStarCount > group.FiveStars.length">{{ t('more', {count: group.FiveStarCount - group.FiveStars.length}) }}</span>
        </dd>
        <dd v-if="group.FourStarCount">{{ t('fourStars', {count: group.FourStarCount}) }}</dd>
      </div>
    </dl>
    <div v-if="flow.importSuccess?.Receipt" class="new-pull-details">
      <button :id="`${panelId}-toggle`" type="button" class="action-button" :aria-expanded="flow.newPullsExpanded"
        :aria-controls="panelId" @click="flow.toggleNewPulls()">{{ t('view') }}</button>
      <section v-show="flow.newPullsExpanded" :id="panelId" :aria-labelledby="`${panelId}-toggle`" class="new-pull-panel">
        <p role="status">{{ flow.newPullsLoading ? t('loading') : page ? t('page', {page: page.index + 1}) : '' }}</p>
        <div v-if="flow.failedPage !== null" class="guide-error">
          <p role="alert">{{ t('loadFailed') }}</p>
          <button type="button" class="action-button" @click="flow.loadNewPulls(flow.failedPage)">{{ t('retry') }}</button>
        </div>
        <template v-if="page">
          <table :aria-label="t('view')" :aria-busy="flow.newPullsLoading">
            <thead><tr>
              <th scope="col">{{ t('date') }}</th><th scope="col">{{ t('reward') }}</th>
              <th scope="col">{{ t('category') }}</th><th scope="col">{{ t('rarity') }}</th>
            </tr></thead>
            <tbody>
              <tr v-for="(row, index) in page.Rows" :key="index">
                <td>
                  <time v-if="row.Timestamp <= 8_640_000_000_000" :datetime="new Date(row.Timestamp * 1000).toISOString()">{{ formatter.format(row.Timestamp * 1000) }}</time>
                  <span v-else>—</span>
                </td>
                <td>{{ rewardName(row.Reward) }}</td>
                <td>{{ categoryName(row.Category) }}</td>
                <td>{{ rarity(row.Rarity, row.Category) }}</td>
              </tr>
            </tbody>
          </table>
          <div v-if="page.HasMore || page.index > 0" class="editor-actions">
            <button type="button" class="action-button" :aria-disabled="flow.newPullsLoading || page.index === 0" @click="changePage(-1)">{{ t('previous') }}</button>
            <button type="button" class="action-button" :aria-disabled="flow.newPullsLoading || !page.HasMore" @click="changePage(1)">{{ t('next') }}</button>
          </div>
        </template>
      </section>
    </div>
    <p v-if="security.error" class="guide-error" role="status">{{ $t('syncSuccess.cleanupFailed') }}</p>
    <p v-else-if="security.status && (security.removed || security.status.Certificate?.Trusted)" class="detail-note">{{ $t(security.removed ? 'syncSuccess.removed' : 'syncSuccess.kept') }}</p>
    <div v-if="flow.refreshError" class="guide-error" role="alert">
      <p>{{ $t('syncSuccess.refreshFailed') }}</p>
      <details v-if="!privateView"><summary>{{ $t('guide.technical') }}</summary><p class="break-all">{{ flow.refreshError }}</p></details>
    </div>
    <div class="editor-actions">
      <button type="button" class="action-button primary-action" @click="view">{{ $t('syncSuccess.view') }}</button>
      <button type="button" class="action-button" @click="flow.dismissSuccess()">{{ $t('syncSuccess.settings') }}</button>
    </div>
  </section>
</template>

<style scoped>
.import-breakdown, .new-pull-details, .new-pull-panel {display:grid;gap:10px;min-width:0}
.import-breakdown {margin:0}
.import-breakdown div {border-block-start:1px solid var(--ui-border);padding-block-start:8px;overflow-wrap:anywhere}
.import-breakdown dt, .new-pull-panel th {color:var(--ui-text);font-weight:650}
.import-breakdown dd {margin:0}
.new-pull-details > button {justify-self:start}
.new-pull-panel table {width:100%;border-collapse:collapse;overflow-wrap:anywhere}
.new-pull-panel :is(th, td) {padding:6px;text-align:start;vertical-align:top;border-block-end:1px solid var(--ui-border)}
.new-pull-panel button[aria-disabled='true'] {color:var(--ui-muted);cursor:default}
</style>

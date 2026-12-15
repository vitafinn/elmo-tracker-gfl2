<script setup lang="ts">
import {computed, onScopeDispose, ref, watch} from 'vue'
import {useI18n} from 'vue-i18n'
import {bannerTargetsMessages} from '../i18n/bannerTargets'
import RewardIcon from './RewardIcon.vue'
import {bannerStatusAt, countPulledTargets, nextBannerExpiry, STANDARD_TARGET_POOL, type BannerTarget} from '../utils/bannerTargets'

const props = defineProps<{banners: BannerTarget[]; loadState: 'loading' | 'ready' | 'failed'; poolType: number}>()
const emit = defineEmits<{retry: []}>()
const {t, locale} = useI18n({useScope: 'local', messages: bannerTargetsMessages, fallbackLocale: 'en'})
const date = computed(() => new Intl.DateTimeFormat(locale.value === 'kr' ? 'ko' : locale.value, {
  dateStyle: 'medium', timeStyle: 'short',
}))
const number = computed(() => new Intl.NumberFormat(date.value.resolvedOptions().locale))
const options = computed(() => props.banners.flatMap(banner => banner.options))
const pulled = computed(() => countPulledTargets(options.value))
const total = computed(() => new Set(options.value.map(option => option.id)).size)
const now = ref(Date.now() / 1000)
const rows = computed(() => props.banners.map(banner => ({banner, status: bannerStatusAt(banner, now.value)})))
let expiryTimer: ReturnType<typeof setTimeout> | undefined

function updateClock() {
  clearTimeout(expiryTimer)
  now.value = Date.now() / 1000
  const next = nextBannerExpiry(props.banners, now.value)
  if (next !== null) expiryTimer = setTimeout(updateClock, Math.min(2 ** 31 - 1, Math.ceil((next - now.value) * 1000)))
}
watch(() => props.banners, updateClock, {immediate: true})
onScopeDispose(() => clearTimeout(expiryTimer))

function timing(banner: BannerTarget, status: string) {
  if (status !== 'unknown' && banner.endTime > 0 && banner.endTime < 253402300800) {
    return t(`bannerTargets.${status === 'expired' ? 'ended' : 'ends'}`, {date: date.value.format(banner.endTime * 1000)})
  }
  if (status === 'expired') return t('bannerTargets.closed')
  if (status === 'unknown') return t('bannerTargets.unknown')
  return ''
}
</script>

<template>
  <section class="banner-targets" :aria-label="t('bannerTargets.availableTargets')">
    <details v-if="banners.length" class="roster">
      <summary>
        <span class="roster-heading">{{ t('bannerTargets.availableTargets') }}</span>
        <span v-if="total" class="muted roster-count">{{ t('bannerTargets.pulledTargets', {pulled: number.format(pulled), count: number.format(total)}) }}</span>
      </summary>
      <div class="roster-list">
        <article v-for="{banner, status} in rows" :key="banner.bannerId">
          <header v-if="poolType !== -5 && (poolType !== STANDARD_TARGET_POOL || rows.length > 1 || status !== 'active' || banner.endTime > 0)">
            <strong>{{ banner.name || t('bannerTargets.bannerId', {id: banner.bannerId}) }}</strong>
            <span v-if="timing(banner, status)" class="muted">{{ timing(banner, status) }}</span>
          </header>
          <ul v-if="banner.options.length" class="target-grid">
            <li v-for="option in banner.options" :key="option.id" :class="{'has-copies': option.copies > 0}">
              <span class="target-label">
                <RewardIcon :item-id="option.id" :item-type="option.kind === 'doll' ? 10 : option.kind === 'weapon' ? 20 : option.kind ? 0 : undefined"/>
                <span>{{ option.name || t('bannerTargets.targetId', {id: option.id}) }}</span>
              </span>
              <template v-if="option.copies > 0">
                <strong class="copy-count" aria-hidden="true">✓ ×{{ number.format(option.copies) }}</strong>
                <span class="sr-only">{{ t('bannerTargets.copies', {count: number.format(option.copies)}) }}</span>
              </template>
            </li>
          </ul>
          <p v-else class="muted">{{ t('bannerTargets.noOptions') }}</p>
        </article>
      </div>
    </details>
    <p v-if="loadState === 'loading' && !banners.length" class="muted" role="status">{{ t('bannerTargets.loading') }}</p>
    <div v-else-if="loadState === 'failed'" class="roster-status">
      <p class="muted" role="status">{{ t('bannerTargets.loadFailed') }}</p>
      <button type="button" class="text-link" @click="emit('retry')">{{ t('bannerTargets.retry') }}</button>
    </div>
    <p v-else-if="!banners.length" class="muted">{{ t('bannerTargets.noOptions') }}</p>
  </section>
</template>

<style scoped>
.banner-targets { min-width:0; font-size:.925rem; color:var(--ui-text); }
.banner-targets p { margin:0; }
.roster summary { cursor:pointer; color:var(--ui-action); padding-block:.5rem; overflow-wrap:anywhere; }
.roster-heading { font-weight:650; }
.roster-count { margin-inline-start:.65rem; font-variant-numeric:tabular-nums; }
.roster-list { display:grid; gap:.85rem; padding-block:.25rem .5rem; }
.roster-list article { display:grid; gap:.45rem; min-width:0; }
.roster-list header, .roster-status { display:flex; align-items:baseline; flex-wrap:wrap; gap:.3rem .75rem; }
.muted { color:var(--ui-muted); }
.target-grid { display:grid; grid-template-columns:repeat(auto-fill,minmax(min(100%,10.5rem),1fr)); gap:.45rem; margin:0; padding:0; list-style:none; }
.target-grid li { display:flex; align-items:center; justify-content:space-between; gap:.35rem; min-width:0; overflow-wrap:anywhere; padding:.4rem .65rem; border:1px solid var(--ui-border); border-radius:7px; background:var(--ui-input); }
.target-label { display:flex; align-items:center; gap:.35rem; min-width:0; }
.target-grid .has-copies { color:var(--ui-success); background:var(--ui-success-bg); border-color:var(--ui-success-border); }
.copy-count { white-space:nowrap; font-variant-numeric:tabular-nums; }
:where(button, summary):focus-visible { outline:2px solid var(--ui-focus); outline-offset:2px; }
</style>

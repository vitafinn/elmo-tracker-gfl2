<script setup lang="ts">
import {computed} from 'vue'
import {useI18n} from 'vue-i18n'
import type {handler} from '../../wailsjs/go/models'
import {characterDetailsMessages} from '../i18n/characterDetails'
import {oddsFor} from '../utils/itemHistory'

const props = defineProps<{pull: handler.DisplayRecord}>()
const {t, locale} = useI18n({useScope: 'local', messages: characterDetailsMessages})
const number = computed(() => new Intl.NumberFormat(locale.value === 'kr' ? 'ko' : locale.value))
const basis = computed(() => props.pull.CostBasis)
const loss = computed(() => {
  const previous = props.pull.PreviousLoss
  if (!previous || !['linked', 'recordedLoss', 'carried', 'unknownRarity'].includes(basis.value)) return
  if (previous.Count > 0 && props.pull.Count > 0 && previous.Count + props.pull.Count === props.pull.AcquisitionCount) return previous
})
const estimatedLoss = computed(() => basis.value === 'unknownRarity')
const estimatedTotal = computed(() => Boolean(props.pull.SequenceEstimated) || estimatedLoss.value || basis.value === 'carried')
function pulls(count: number, estimated = false) {
  if (!Number.isSafeInteger(count) || count <= 0) return '—'
  return t('guide.pulls', {count: `${estimated ? '≈' : ''}${number.value.format(count)}`})
}
</script>

<template>
  <div class="copy-acquisition" :data-cost-basis="basis">
    <div v-if="loss" class="copy-ledger">
      <dl class="copy-ledger-loss" :class="{'is-estimated': estimatedLoss}" :data-loss-id="loss.ID">
        <dt>{{ t(estimatedLoss ? 'copyDetails.estimatedLoss' : 'copyDetails.previousLoss') }}</dt>
        <dd class="copy-ledger-count">{{ pulls(loss.Count, basis === 'unknownRarity') }}</dd>
        <dd>{{ loss.Name || t('recordedPulls.unknownReward') }}</dd>
        <dd v-if="loss.BannerName || loss.BannerID > 0" class="copy-ledger-banner">
          {{ [loss.BannerName, loss.BannerID > 0 && t('selector.banner', {id: loss.BannerID})].filter(Boolean).join(' · ') }}
        </dd>
      </dl>
      <span class="copy-ledger-operator" aria-hidden="true">+</span>
      <dl class="copy-ledger-reward">
        <dt>{{ t('copyDetails.rewardPulls') }}</dt>
        <dd class="copy-ledger-count">{{ pulls(pull.Count, pull.SequenceEstimated) }}</dd>
        <dd>{{ pull.Name || t('recordedPulls.unknownReward') }}</dd>
      </dl>
      <span class="copy-ledger-operator" aria-hidden="true">=</span>
      <dl class="copy-ledger-total">
        <dt>{{ t('acquisition.highestTotal') }}</dt>
        <dd class="copy-ledger-count">{{ pulls(pull.AcquisitionCount || pull.Count, estimatedTotal) }}</dd>
      </dl>
    </div>
    <p v-else class="copy-direct">
      <span>{{ t('copyDetails.rewardPulls') }}</span>
      <strong>{{ pulls(pull.Count, estimatedTotal) }}</strong>
    </p>
    <p v-if="['bannerUnknown', 'unknown', 'incomplete', 'unknownRarity'].includes(basis) || loss" class="detail-note cost-basis"
      :class="{'cost-caveat': !['linked', 'recordedLoss'].includes(basis)}">
      {{ t(`acquisition.basis.${basis}`, {count: loss?.Count, odds: oddsFor(pull.PoolType)}) }}
    </p>
  </div>
</template>

<style scoped>
.copy-acquisition { display:grid; gap:8px; min-width:0; container-type:inline-size }
.copy-direct { display:flex; flex-wrap:wrap; align-items:baseline; gap:.25rem .65rem; color:var(--ui-muted); margin:0 }
.copy-direct strong { color:var(--ui-text); font-variant-numeric:tabular-nums; font-size:1.12em }
.copy-ledger { display:flex; align-items:stretch; gap:.45rem; margin:0; overflow-wrap:anywhere }
.copy-ledger > dl {
  display:flex; flex:1; flex-direction:column; align-items:flex-start; gap:.15rem; min-width:0;
  margin:0; padding:.55rem .65rem; border:1px solid var(--ui-border); border-radius:8px;
}
.copy-ledger dt, .copy-ledger-banner { color:var(--ui-muted); font-size:calc(13px * var(--text-scale)); line-height:1.35 }
.copy-ledger dd { margin:0; color:var(--ui-text) }
.copy-ledger .copy-ledger-banner { color:var(--ui-muted) }
.copy-ledger .copy-ledger-count { font-size:calc(19px * var(--text-scale)); font-weight:700; font-variant-numeric:tabular-nums; line-height:1.3 }
.copy-ledger-operator { align-self:center; color:var(--ui-muted); line-height:1 }
.copy-ledger > .copy-ledger-loss { background:var(--ui-loss-bg); border-color:var(--ui-loss) }
.copy-ledger > .copy-ledger-loss.is-estimated { background:var(--ui-input); border-color:var(--ui-control-border); border-style:dashed }
.copy-ledger > .copy-ledger-reward { background:var(--ui-input) }
.copy-ledger > .copy-ledger-total { background:var(--ui-selected); border-color:var(--ui-action) }
.copy-ledger-total dt { color:var(--ui-text) }
.cost-basis { margin:0 }
@container (max-width: 31rem) {
  .copy-ledger { flex-direction:column; gap:.25rem }
  .copy-ledger > dl {
    display:grid; grid-template-columns:minmax(0,1fr) minmax(0,45%); column-gap:.5rem; align-items:baseline;
  }
  .copy-ledger-count { text-align:end }
  .copy-ledger-banner { grid-column:1/-1 }
}
@container (max-width: 17rem) {
  .copy-ledger > :is(.copy-ledger-loss,.copy-ledger-reward,.copy-ledger-total) { grid-template-columns:minmax(0,1fr) }
  .copy-ledger-count { text-align:start }
}
</style>

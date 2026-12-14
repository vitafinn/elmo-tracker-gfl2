<script lang="ts">
import {createRewardIconLookup} from '../utils/rewardIcons'

const findRewardIcon = createRewardIconLookup(import.meta.glob<string>('../assets/rewards/{doll,weapon}/*.webp', {
  eager: true, query: '?url&no-inline', import: 'default',
}))
export const hasBundledRewardArtwork = findRewardIcon.hasArtwork
</script>

<script setup lang="ts">
import {computed, ref, shallowRef, watch} from 'vue'

const props = defineProps<{itemId?: number; itemType?: number}>()
const icon = computed(() => findRewardIcon(props.itemId, props.itemType))
const image = shallowRef<HTMLImageElement | null>(null)
const failed = ref(false)

watch([() => props.itemId, () => props.itemType], () => { failed.value = false })

function hideFailedImage(event: Event) {
  if (event.currentTarget === image.value) failed.value = true
}
</script>

<template>
  <img v-if="icon && !failed" :key="itemId" ref="image" class="reward-icon" :class="`reward-icon--${icon.kind}`"
    :src="icon.url" :srcset="icon.srcset" :sizes="icon.srcset ? 'auto, 160px' : undefined"
    :width="icon.kind === 'weapon' ? 46 : 36" height="36" alt="" aria-hidden="true"
    loading="lazy" decoding="async" draggable="false" @error="hideFailedImage">
</template>

<style scoped>
.reward-icon {
  display:block;
  flex:none;
  inline-size:2.25rem;
  block-size:2.25rem;
  max-inline-size:none;
  border-radius:5px;
  background:transparent;
  object-fit:cover;
  object-position:top center;
  pointer-events:none;
}
.reward-icon--doll { margin-inline-end:.625rem }
.reward-icon--weapon {
  inline-size:2.875rem;
  object-fit:contain;
  object-position:center;
}
:where([data-density='compact']) .reward-icon { inline-size:2rem; block-size:2rem }
:where([data-density='compact']) .reward-icon--weapon { inline-size:2.625rem }
</style>

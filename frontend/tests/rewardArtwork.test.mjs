import test from 'node:test'
import assert from 'node:assert/strict'
import {createRewardIconLookup} from '../src/utils/rewardIcons.ts'

test('optional artwork variants stay attached to the exact item and respect the thumbnail fallback', () => {
  const lookup = createRewardIconLookup({
    '../assets/rewards/doll/1021.webp': '/face.webp',
    '../assets/rewards/doll/1021.320w.webp': '/face-large.webp',
    '../assets/rewards/doll/1025.webp': '/other.webp',
    '../assets/rewards/weapon/1021.256w.webp': '/wrong-kind.webp',
    '../assets/rewards/weapon/11007.webp': '/icon.webp',
    '../assets/rewards/weapon/11007.384w.webp': '/icon-large.webp',
    '../assets/rewards/doll/9999.320w.webp': '/no-thumbnail.webp',
  })
  assert.equal(lookup.hasArtwork, true)
  assert.equal(lookup(1021, 10).url, '/face.webp')
  assert.equal(lookup(1021, 10).srcset, '/face.webp 96w, /face-large.webp 320w')
  assert.equal(lookup(1025).srcset, undefined)
  assert.equal(lookup(1021, 20), undefined)
  assert.equal(lookup(11007, 20).srcset, '/icon.webp 128w, /icon-large.webp 384w')
  assert.equal(lookup(9999), undefined)
})

test('artwork availability requires a usable thumbnail', () => {
  assert.equal(createRewardIconLookup({}).hasArtwork, false)
  assert.equal(createRewardIconLookup({
    '../assets/rewards/doll/1021.320w.webp': '/variant.webp',
    '../assets/rewards/doll/1025.webp': '',
    '../assets/rewards/doll/1027.webp': '/ambiguous-doll.webp',
    '../assets/rewards/weapon/1027.webp': '/ambiguous-weapon.webp',
  }).hasArtwork, false)
})

import {defineStore} from 'pinia'
import {computed, ref, watch} from 'vue'
import type {handler} from '../../wailsjs/go/models'
import {GetOutfitInfo, GetPoolInfo, GetPoolNavigation} from '../../wailsjs/go/handler/App'
import {useThemeStore} from './themeStore'
import {useUserStore} from './userStore'
import {NotifyError} from '../utils/notify'
import {readPoolPreference, readRecentPools, savePoolPreference, saveRecentPools} from '../utils/workspacePreferences'

type PoolDetails = {
    userId: number
    poolType: number
    poolInfo?: handler.PoolInfo
    outfitInfo?: handler.OutfitInfo
}

export const usePoolStore = defineStore('pool', () => {
    const users = useUserStore()
    const theme = useThemeStore()
    const selectedPool = ref<number>()
    const recentPools = ref<number[]>([])
    const menu = ref<{userId: number; items: handler.PoolNavigationItem[]}>()
    const details = ref<PoolDetails>()
    const status = ref<{userId: number; loading: boolean; error: boolean}>()
    let generation = 0
    let pendingMenu: {userId: number; result: ReturnType<typeof GetPoolNavigation>} | undefined

    const currentMenu = computed(() => menu.value?.userId === users.userId ? menu.value : undefined)
    const nextChange = computed(() => (currentMenu.value?.items ?? []).reduce((soonest, item) => {
        const date = item.nextChange ?? 0
        return date > 0 && (!soonest || date < soonest) ? date : soonest
    }, 0))
    const poolTypes = computed(() => (currentMenu.value?.items ?? [])
        .filter(item => !theme.hideUnusedPools || !item.unused)
        .map(item => item.poolType))
    const hiddenPoolCount = computed(() => (currentMenu.value?.items.length ?? 0) - poolTypes.value.length)
    const unusedPoolCount = computed(() => currentMenu.value?.items.filter(item => item.unused).length ?? 0)
    const poolType = computed<number | undefined>(() => {
        if (selectedPool.value !== undefined && poolTypes.value.includes(selectedPool.value)) return selectedPool.value
        const hiddenSelection = currentMenu.value?.items.some(item => item.poolType === selectedPool.value && item.unused)
        const recent = selectedPool.value === undefined || hiddenSelection
            ? recentPools.value.find(type => poolTypes.value.includes(type)) : undefined
        const firstInUse = currentMenu.value?.items.find(item => !item.unused)
        return recent ?? firstInUse?.poolType ?? poolTypes.value[0]
    })
    const currentDetails = computed(() => details.value?.userId === users.userId && details.value?.poolType === poolType.value
        ? details.value : undefined)
    const poolInfo = computed(() => currentDetails.value?.poolInfo)
    const outfitInfo = computed(() => currentDetails.value?.outfitInfo)
    const loading = computed(() => status.value?.userId === users.userId && status.value?.loading === true)
    const loadError = computed(() => status.value?.userId === users.userId && status.value?.error === true)

    // Forget the old snapshot on account changes, including a switch back before a response arrives.
    watch(() => users.userId, userId => {
        generation++
        pendingMenu = undefined
        menu.value = undefined
        details.value = undefined
        status.value = undefined
        selectedPool.value = readPoolPreference(userId)
        recentPools.value = userId ? readRecentPools(userId) : []
    }, {flush: 'sync', immediate: true})

    function rememberSelection(type: number | undefined) {
        const userId = users.userId
        if (!userId || type === selectedPool.value) return
        selectedPool.value = type
        if (type !== undefined) {
            recentPools.value = [type, ...recentPools.value.filter(recent => recent !== type)]
        }
        saveRecentPools(userId, recentPools.value)
        savePoolPreference(userId, type)
    }

    async function refresh(silent: boolean, refreshMenu: boolean) {
        const userId = users.userId
        if (!userId) return
        const request = ++generation
        const isCurrent = () => request === generation && userId === users.userId
        status.value = {userId, loading: !silent || !currentDetails.value, error: false}

        try {
            if (refreshMenu || !currentMenu.value || pendingMenu?.userId === userId) {
                const pending = !refreshMenu && pendingMenu?.userId === userId
                    ? pendingMenu : {userId, result: GetPoolNavigation(userId)}
                pendingMenu = pending
                try {
                    const items = await pending.result
                    if (!isCurrent()) return
                    menu.value = {userId, items: items ?? []}
                } finally {
                    if (pendingMenu === pending && isCurrent()) pendingMenu = undefined
                }
            }

            const type = poolType.value
            rememberSelection(type)
            if (type === undefined) {
                details.value = undefined
                return
            }
            if (!currentDetails.value) status.value.loading = true
            const result: PoolDetails = type === 9 || type === 10
                ? {userId, poolType: type, outfitInfo: await GetOutfitInfo(userId, type)}
                : {userId, poolType: type, poolInfo: await GetPoolInfo(userId, type)}
            if (isCurrent()) details.value = result
        } catch (err) {
            if (isCurrent()) {
                status.value = {userId, loading: false, error: true}
                NotifyError('Error', err)
            }
        } finally {
            if (isCurrent()) status.value!.loading = false
        }
    }

    const updatePoolInfo = (silent = false) => refresh(silent, true)
    const refreshDetails = () => refresh(false, false)

    function selectPool(type: number) {
        if (type === poolType.value || !poolTypes.value.includes(type)) return
        rememberSelection(type)
        void refreshDetails()
    }

    watch(() => theme.hideUnusedPools, () => {
        if (currentMenu.value && poolType.value !== selectedPool.value) void refreshDetails()
    }, {flush: 'sync'})

    return {poolType, poolTypes, hiddenPoolCount, unusedPoolCount, nextChange, poolInfo, outfitInfo, loading, loadError, updatePoolInfo, refreshDetails, selectPool}
})

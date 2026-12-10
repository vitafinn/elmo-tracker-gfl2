import {defineStore} from 'pinia'
import {computed, ref, watch} from 'vue'
import type {handler} from '../../wailsjs/go/models'
import {GetOutfitInfo, GetPoolInfo, GetPoolNavigation} from '../../wailsjs/go/handler/App'
import {useThemeStore} from './themeStore'
import {useUserStore} from './userStore'
import {NotifyError} from '../utils/notify'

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
    const menu = ref<{userId: number; items: handler.PoolNavigationItem[]}>()
    const details = ref<PoolDetails>()
    const status = ref<{userId: number; loading: boolean; error: boolean}>()
    let generation = 0
    let pendingMenu: {userId: number; result: ReturnType<typeof GetPoolNavigation>} | undefined

    const currentMenu = computed(() => menu.value?.userId === users.userId ? menu.value : undefined)
    const poolTypes = computed(() => (currentMenu.value?.items ?? [])
        .filter(item => !theme.hideUnusedPools || !item.unused)
        .map(item => item.poolType))
    const hiddenPoolCount = computed(() => (currentMenu.value?.items.length ?? 0) - poolTypes.value.length)
    const poolType = computed<number | undefined>(() => {
        if (selectedPool.value !== undefined && poolTypes.value.includes(selectedPool.value)) return selectedPool.value
        const firstInUse = currentMenu.value?.items.find(item => !item.unused)
        return firstInUse?.poolType ?? poolTypes.value[0]
    })
    const currentDetails = computed(() => details.value?.userId === users.userId && details.value?.poolType === poolType.value
        ? details.value : undefined)
    const poolInfo = computed(() => currentDetails.value?.poolInfo)
    const outfitInfo = computed(() => currentDetails.value?.outfitInfo)
    const loading = computed(() => status.value?.userId === users.userId && status.value?.loading === true)
    const loadError = computed(() => status.value?.userId === users.userId && status.value?.error === true)

    // Forget the old snapshot on account changes, including a switch back before a response arrives.
    watch(() => users.userId, () => {
        generation++
        pendingMenu = undefined
        menu.value = undefined
        details.value = undefined
        status.value = undefined
    }, {flush: 'sync'})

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
            if (type === undefined) {
                selectedPool.value = undefined
                details.value = undefined
                return
            }
            selectedPool.value = type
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
        selectedPool.value = type
        void refreshDetails()
    }

    watch(() => theme.hideUnusedPools, () => {
        const type = poolType.value
        if (type === selectedPool.value) return
        void refreshDetails()
    }, {flush: 'sync'})

    return {poolType, poolTypes, hiddenPoolCount, poolInfo, outfitInfo, loading, loadError, updatePoolInfo, refreshDetails, selectPool}
})

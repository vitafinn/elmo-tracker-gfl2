import {defineStore} from "pinia";
import {ref} from "vue";
import {model} from "../../wailsjs/go/models.ts";
import {GetSetting, GetUserList, SetSetting} from "../../wailsjs/go/handler/App";
import {NotifyError} from "../utils/notify.ts";
import User = model.User;

const getSettingUserId = async () => {
    let settingUserId = 0

    await GetSetting("lastUserId").then(res => {
        if (res) {
            settingUserId = parseInt(res)
        }
    }).catch(err => {
        NotifyError('Error', err)
    })

    return settingUserId
}

export const useUserStore = defineStore('user', () => {
    const userId = ref<number>()
    const initialized = ref(false)
    const userList = ref<User[]>([])
    const historyCheckRevision = ref(0)
    let pendingSelectionSave = Promise.resolve()

    const updateUserId = async (newUserId: number) => {
        userId.value = newUserId
        pendingSelectionSave = pendingSelectionSave.then(async () => {
            if (userId.value === newUserId) await SetSetting("lastUserId", newUserId.toString())
        }).catch(err => {
            if (userId.value === newUserId) NotifyError('Error', err)
        })
        await pendingSelectionSave
    }

    const updateUserList = async () => {
        await GetUserList().then((res) => {
            if (res) {
                userList.value = res;
                if (!userList.value.some(user => user.id === userId.value)) {
                    userId.value = userList.value[0]?.id;
                }
            }
        }).catch(err => {
            NotifyError('Error', err)
        })
    }

    const init = async () => {
        userId.value = await getSettingUserId()
        await updateUserList()
        initialized.value = true
    }

    const historyCheckCommitted = () => {
        historyCheckRevision.value++
    }

    return {userId, initialized, userList, updateUserId, updateUserList, init, historyCheckRevision, historyCheckCommitted}
})

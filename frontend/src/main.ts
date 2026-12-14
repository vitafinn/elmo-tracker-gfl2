import {createApp} from 'vue'
import './style.css'
import './appearance.css'
import 'element-plus/theme-chalk/el-notification.css'
import 'element-plus/theme-chalk/el-loading.css'
import 'element-plus/theme-chalk/el-message-box.css'
import 'element-plus/theme-chalk/el-button.css'
import App from './App.vue'
import {createPinia} from 'pinia'
import {createI18n} from "vue-i18n";
import zhCN from './i18n/zh-CN.ts';
import zhTW from './i18n/zh-TW.ts';
import en from './i18n/en';
import ja from './i18n/ja';
import kr from './i18n/kr.ts';
import {savedConnectionMessages} from './i18n/savedConnection';
import {workspaceMessages} from './i18n/workspace';
import {pullReviewMessages} from './i18n/pullReview';
import {filteredHistoryMessages} from './i18n/filteredHistory';
import {pullDistributionMessages} from './i18n/pullDistribution';
import {historyLayoutMessages} from './i18n/historyLayout';

function historyMessages(locale: keyof typeof filteredHistoryMessages) {
    return {
        ...pullReviewMessages[locale],
        ...filteredHistoryMessages[locale],
        ...pullDistributionMessages[locale],
        ...historyLayoutMessages[locale],
    }
}

const pinia = createPinia()

const i18n = createI18n({
    composition: true,
    locale: 'en',
    fallbackLocale: 'en',
    messages: {
        'zh-CN': {...zhCN, ...historyMessages('zh-CN'), savedConnection: savedConnectionMessages['zh-CN'], workspace: workspaceMessages['zh-CN']},
        'zh-TW': {...zhTW, ...historyMessages('zh-TW'), savedConnection: savedConnectionMessages['zh-TW'], workspace: workspaceMessages['zh-TW']},
        en: {...en, ...historyMessages('en'), savedConnection: savedConnectionMessages.en, workspace: workspaceMessages.en},
        ja: {...ja, ...historyMessages('ja'), savedConnection: savedConnectionMessages.ja, workspace: workspaceMessages.ja},
        kr: {...kr, ...historyMessages('kr'), savedConnection: savedConnectionMessages.kr, workspace: workspaceMessages.kr},
    }
})

createApp(App).use(pinia).use(i18n).mount('#app')

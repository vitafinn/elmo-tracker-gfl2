import extra from './zh-TW-extra'
export default {
    ...extra,
    mysteryBox: {
      "detailsHint": "掉落率、間隔與獎勵",
      "dollComparison": "{name} 掉落 · 近期與全部",
      "dollCopies": "{name} 副本",
      "dollGapCount": "{name} 副本之間有 {count} 個完整間隔",
      "dollGaps": "{name} 副本之間的抽數",
      "dollOnly": "僅 {name}",
      "dollSampleNote": "近期統計使用有日期的記錄。比率按樣本中的全部記錄計算。",
      "monthDollCounts": "{pulls} 抽 · {name} 副本 {fiveStars} 個",
      "noDollGaps": "沒有完整記錄的 {name} 副本間隔。",
      "pullsSinceDoll": "距離上次獲得 {name} 的抽數",
      "rewardPeriod": "日期範圍",
      "thisMonth": "本月",
      "last30Days": "最近 30 天",
      "customDates": "自訂日期",
      "fromDate": "開始日期",
      "throughDate": "結束日期",
      "invalidDates": "請選擇有效的起訖日期，開始日期不能晚於結束日期。",
      "selectedDates": "日期 · {range}",
      "recordedInPeriod": "已記錄 {total} 抽",
      "latestInPeriod": "最新儲存的抽卡記錄 {date}",
      "details": "詳細資料",
      "savedPulls": "已記錄 {total} 抽",
      "medianGap": "間隔中位數 {count} 抽",
      "allMonths": "查看所有月份",
      "allRewards": "全部獎勵",
      "resources": "資源",
      "viewRewardPulls": "查看 {name} 的 {count} 筆掉落記錄，道具 {id}",
      allPulls: '全部抽取紀錄',
      boxFiveStar: '箱內五星抽取',
      copies: '{count} 個',
      dollRate: '佔已記錄抽取的 {rate}（{count}/{total}）',
      lastPulled: '上次獲得於 {date}',
      pullsSinceCopy: '距上次獲得的抽數',
      openCopy: '查看 {name} 的取得詳情，{date}，紀錄 {id}',
      payoutPerDrop: '每次掉落數量',
      estimatedEarned: '估算獲得總量',
      payoutUnknown: '數量未知',
      "payoutNote": "根據遊戲目前的單次獎勵數量估算歷史所得。",
      itemRarity: '物品稀有度',
      boxTier: '箱內星級 {tier}★',
      unknownBoxTier: '箱內星級未知',
      fiveStar: '箱內五星',
      tierNote: '五星統計以箱內獎勵列表標示的星級為準。',
      rarityMix: '物品稀有度分布',
      observedTotal: '已記錄 {total} 抽 · 按獎勵物品等級統計佔比',
      unknown: '未知',
      rewards: '各獎勵掉落統計',
      "rewardHint": "選擇掉落次數可查看對應記錄。",
      count: '次數',
      share: '佔比',
      trends: '五星間隔與趨勢',
      gaps: '五星間隔',
      noGaps: '現有紀錄中沒有完整的五星間隔。',
      gapCount: '共 {count} 個完整間隔，抽數計至下一次獲得五星。',
      median: '中位數',
      shortest: '最短',
      longest: '最長',
      monthly: '每月紀錄',
      utcMonths: '月份按 UTC 劃分。未納入 {count} 筆無日期紀錄。',
      noDatedPulls: '沒有含日期的抽卡紀錄。',
      monthCounts: '{pulls} 抽 · {fiveStars} 次箱內五星',
      comparison: '近期與歷史總覽',
      sampleNote: '近期樣本僅使用有日期的抽卡紀錄。佔比以樣本總抽數為分母，包含箱內星級未知的紀錄。',
      recent: '最近 {limit} 次有日期的抽卡',
      lifetime: '全部歷史',
      unknownCount: '{count} 抽箱內星級未知',
      dolls: '人形',
      noDolls: '沒有已識別的人形抽卡紀錄。',
      filteredReward: '獎勵篩選 · {name}（物品編號 {id}）',
      clearFilter: '清除獎勵篩選'
    },
    release: {
        current: '目前版本 {version}',
        releases: '發佈版本',
        available: '有可用更新',
        availableVersion: '有可用更新：{version}。開啟發佈頁面'
    },
    window: {
        title: "Elmo Tracker"
    },
    historyStatus: {
      lastCheck: '上次檢查：{date} · {result}',
      noNewPulls: '沒有新的抽卡紀錄',
      addedPulls: '新增 {count} 筆抽卡紀錄',
    },
    server: {
        cn: '陸服',
        us:'Darkwinter',
        intl:'Haoplay · 全球服',
        jp:'Haoplay · 日服',
        kr:'Haoplay · 韓服',
        tw:'Haoplay · 亞服'
    },
    gacha: {
        unknownType: '採購 #{id}',
        type: {
            9: '外觀採購',
            10: '其他外觀採購',
            2: '常規武器採購（舊）',
            '-5': '獨家採購',
            '-6': '重逢採購·人形',
            '-7': '重逢採購·武器',
            1: '常規採購',
            3: '定向採購',
            4: '軍備提升',
            5: '初始採購',
            6: '自選採購·人形',
            7: '自選採購·軍備',
            8: '神秘箱'
        },
        statistic: {
            totalCount: '記錄總數',
            pityCount: '保底進度',
            rank5Data: '五星數據',
            rank4Data: '四星數據',
            rank3Data: '三星數據',
            rank5Avg: '五星平均抽數',
            upRank5Avg: 'Up五星平均抽數',
            nonUpRate: '五星歪率',
        },
        records: {
            title: '抽卡記錄',
            tip: '物品名稱來自已安裝的遊戲資料，可能與介面語言不同。沒有簡體中文名稱時，軟體會使用繁體中文。'
        }
    },
    sync: {
        button: {
            title: '同步記錄',
            tip: '從伺服器拉取抽卡記錄，匹配到本地數據庫最新記錄後停止'
        },
        loading: '正在同步記錄...',
        result: {
            success: {
                title: '{server} {uid} 同步成功',
                changed: '{poolType} 新增 {count} 條',
                unchanged: '無新增資料'
            },
            error: {
                cn: '陸服同步出錯',
                os: '國際服同步出錯'
            }
        }
    },
    version: {update:{notify:'有新版本可用，是否更新？',latest:'已是最新版本。',confirm:'是',cancel:'否'}},
    theme: {
        change: "更改主題",
        custom: "自訂主題",
        from: "起始顏色",
        to: "結束顏色",
        preview: "預覽效果",
        popular: "流行漸變",
        apply: "應用",
        cancel: "取消"
    }
}

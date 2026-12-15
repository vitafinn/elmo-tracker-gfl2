import extra from './zh-CN-extra'
export default {
    ...extra,
    mysteryBox: {
      "detailsHint": "掉落率、间隔与奖励",
      "dollComparison": "{name} 掉落 · 近期与全部",
      "dollCopies": "{name} 副本",
      "dollGapCount": "{name} 副本之间有 {count} 个完整间隔",
      "dollGaps": "{name} 副本之间的抽数",
      "dollOnly": "仅 {name}",
      "dollSampleNote": "近期统计使用有日期的记录。比率按样本中的全部记录计算。",
      "monthDollCounts": "{pulls} 抽 · {name} 副本 {fiveStars} 个",
      "noDollGaps": "没有完整记录的 {name} 副本间隔。",
      "pullsSinceDoll": "距离上次获得 {name} 的抽数",
      "rewardPeriod": "日期范围",
      "thisMonth": "本月",
      "last30Days": "最近 30 天",
      "customDates": "自选日期",
      "fromDate": "开始日期",
      "throughDate": "结束日期",
      "invalidDates": "请选择有效的起止日期，开始日期不能晚于结束日期。",
      "selectedDates": "日期 · {range}",
      "recordedInPeriod": "已记录 {total} 抽",
      "latestInPeriod": "最新保存的抽卡记录 {date}",
      "details": "详细数据",
      "savedPulls": "已记录 {total} 抽",
      "medianGap": "间隔中位数 {count} 抽",
      "allMonths": "查看所有月份",
      "allRewards": "全部奖励",
      "resources": "资源",
      "viewRewardPulls": "查看 {name} 的 {count} 条掉落记录，道具 {id}",
      allPulls: '全部抽取记录',
      boxFiveStar: '箱内五星抽取',
      copies: '{count} 个',
      dollRate: '占已记录抽取的 {rate}（{count}/{total}）',
      lastPulled: '上次获得于 {date}',
      pullsSinceCopy: '距上次获得的抽数',
      openCopy: '查看 {name} 的获取详情，{date}，记录 {id}',
      payoutPerDrop: '每次掉落数量',
      estimatedEarned: '估算获得总量',
      payoutUnknown: '数量未知',
      "payoutNote": "根据游戏当前的单次奖励数量估算历史所得。",
      itemRarity: '物品稀有度',
      boxTier: '箱内星级 {tier}★',
      unknownBoxTier: '箱内星级未知',
      fiveStar: '箱内五星',
      tierNote: '五星统计以箱内奖励列表标注的星级为准。',
      rarityMix: '物品稀有度分布',
      observedTotal: '已记录 {total} 抽 · 按奖励物品等级统计占比',
      unknown: '未知',
      rewards: '各奖励掉落统计',
      "rewardHint": "选择掉落次数可查看对应记录。",
      count: '次数',
      share: '占比',
      trends: '五星间隔与趋势',
      gaps: '五星间隔',
      noGaps: '现有记录中没有完整的五星间隔。',
      gapCount: '共 {count} 个完整间隔，抽数计至下一次获得五星。',
      median: '中位数',
      shortest: '最短',
      longest: '最长',
      monthly: '月度记录',
      utcMonths: '月份按 UTC 划分。未纳入 {count} 条无日期记录。',
      noDatedPulls: '没有含日期的抽卡记录。',
      monthCounts: '{pulls} 抽 · {fiveStars} 次箱内五星',
      comparison: '近期与历史总览',
      sampleNote: '近期样本仅使用有日期的抽卡记录。占比以样本总抽数为分母，包含箱内星级未知的记录。',
      recent: '最近 {limit} 次有日期的抽卡',
      lifetime: '全部历史',
      unknownCount: '{count} 抽箱内星级未知',
      dolls: '人形',
      noDolls: '没有已识别的人形抽卡记录。',
      filteredReward: '奖励筛选 · {name}（物品编号 {id}）',
      clearFilter: '清除奖励筛选'
    },
    release: {
        current: '当前版本 {version}',
        releases: '发布版本',
        available: '有可用更新',
        availableVersion: '有可用更新：{version}。打开发布页面'
    },
    window: {
        title: "Elmo Tracker"
    },
    historyStatus: {
      lastCheck: '上次检查：{date} · {result}',
      noNewPulls: '没有新的抽卡记录',
      addedPulls: '新增 {count} 条抽卡记录',
    },
    server: {
        cn: '国服',
        us:'Darkwinter',
        intl:'Haoplay · 全球服',
        jp:'Haoplay · 日服',
        kr:'Haoplay · 韩服',
        tw:'Haoplay · 亚服'
    },
    gacha: {
        unknownType: '采购 #{id}',
        type: {
            9: '外观采购',
            10: '其他外观采购',
            2: '常规武器采购（旧）',
            '-5': '独家采购',
            '-6': '重逢采购·人形',
            '-7': '重逢采购·武器',
            1: '常规采购',
            3: '定向采购',
            4: '军备提升',
            5: '初始采购',
            6: '自选采购·人形',
            7: '自选采购·军备',
            8: '神秘箱'
        },
        statistic: {
            totalCount: '记录总数',
            pityCount: '保底进度',
            rank5Data: '五星数据',
            rank4Data: '四星数据',
            rank3Data: '三星数据',
            rank5Avg: '五星平均抽数',
            upRank5Avg: 'Up五星平均抽数',
            nonUpRate: '五星歪率',
        },
        records: {
            title: '抽卡记录',
            tip: '物品名称来自已安装的游戏数据，可能与界面语言不同。没有简体中文名称时，软件会使用繁体中文。'
        }
    },
    sync: {
        button: {
            title: '同步记录',
            tip: '从服务器拉取抽卡记录，匹配到本地数据库最新记录后停止'
        },
        loading: '正在同步记录...',
        result: {
            success: {
                title: '{server} {uid} 同步成功',
                changed: '{poolType} 新增 {count} 条',
                unchanged: '无新增数据'
            },
            error: {
                cn: '国服同步出错',
                os: '国际服同步出错'
            }
        }
    },
    version: {
        update: {
            notify: '有新的版本可用，是否更新？',
            latest: '已是最新版本',
            confirm: '是',
            cancel: '否'
        },
    },
    theme: {
        change: "更改主题",
        custom: "自定义主题",
        from: "起始颜色",
        to: "结束颜色",
        preview: "预览效果",
        popular: "流行渐变",
        apply: "应用",
        cancel: "取消"
    }
}

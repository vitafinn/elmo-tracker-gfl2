const en = {
  historyLayout: {
    label: 'History layout', list: 'List', cards: 'Cards', grid: 'Grid', cap: '{count}-pull cap',
    context: 'Pull details', namedBanner: '{name} banner',
    outcomes: {
      win: 'Won', loss: 'Missed', guaranteed: 'Guaranteed', initial: 'First guarantee',
      featured: 'Featured', offBanner: 'Off-banner', unselected: 'No target',
      beforeSelector: 'Before targets', unknown: 'Unknown',
    },
  },
}

export const historyLayoutMessages: Record<string, typeof en> = {
  en,
  'zh-CN': {historyLayout: {
    label: '历史记录布局', list: '列表', cards: '卡片', grid: '网格', cap: '{count} 抽保底',
    context: '抽卡详情', namedBanner: '{name} 卡池',
    outcomes: {
      win: '命中', loss: '未命中', guaranteed: '保底', initial: '首次',
      featured: '当期 UP', offBanner: '非当期 UP', unselected: '未选目标',
      beforeSelector: '开放前', unknown: '未知',
    },
  }},
  'zh-TW': {historyLayout: {
    label: '歷史紀錄版面', list: '清單', cards: '卡片', grid: '格狀', cap: '{count} 抽保底',
    context: '抽卡詳情', namedBanner: '{name} 卡池',
    outcomes: {
      win: '命中', loss: '未命中', guaranteed: '保底', initial: '首次',
      featured: '當期 UP', offBanner: '非當期 UP', unselected: '未選目標',
      beforeSelector: '開放前', unknown: '未知',
    },
  }},
  ja: {historyLayout: {
    label: '履歴の表示形式', list: 'リスト', cards: 'カード', grid: 'グリッド', cap: '天井 {count} 回',
    context: '募集の詳細', namedBanner: '{name}募集',
    outcomes: {
      win: '的中', loss: '対象外', guaranteed: '確定', initial: '初回',
      featured: 'PU対象', offBanner: 'PU対象外', unselected: '未選択',
      beforeSelector: '選択実装前', unknown: '不明',
    },
  }},
  kr: {historyLayout: {
    label: '기록 레이아웃', list: '목록', cards: '카드', grid: '격자', cap: '최대 {count}회',
    context: '모집 상세', namedBanner: '{name} 모집',
    outcomes: {
      win: '성공', loss: '실패', guaranteed: '확정', initial: '최초',
      featured: '픽업', offBanner: '픽업 외', unselected: '목표 없음',
      beforeSelector: '선택 도입 전', unknown: '알 수 없음',
    },
  }},
}

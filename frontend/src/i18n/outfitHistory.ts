const en = {
  search: 'Search outfit history',
  placeholder: 'Reward, season or doll name',
  allCategories: 'All reward categories',
  fullHistory: 'Full history · {pulls}',
  fullSeason: 'All saved pulls in this season',
  matches: '{shown} of {total} saved pulls match',
}

export const outfitHistoryMessages: Record<string, {outfitHistory: typeof en}> = {
  en: {outfitHistory: en},
  ja: {outfitHistory: {
    search: '衣装の募集履歴を検索',
    placeholder: '報酬・シーズン・人形の名前',
    allCategories: 'すべての報酬カテゴリ',
    fullHistory: '全履歴 · {pulls}',
    fullSeason: 'このシーズンの全募集記録',
    matches: '記録された募集 {total} 件中 {shown} 件が該当',
  }},
  kr: {outfitHistory: {
    search: '의상 모집 기록 검색',
    placeholder: '보상, 시즌 또는 인형 이름',
    allCategories: '모든 보상 분류',
    fullHistory: '전체 기록 · {pulls}',
    fullSeason: '이 시즌의 전체 모집 기록',
    matches: '저장된 모집 {total}건 중 {shown}건 일치',
  }},
  'zh-CN': {outfitHistory: {
    search: '搜索外观采购记录',
    placeholder: '奖励、赛季或人形名称',
    allCategories: '所有奖励类别',
    fullHistory: '完整记录 · {pulls}',
    fullSeason: '本赛季的全部已保存采购',
    matches: '符合条件的采购：{shown} / {total}',
  }},
  'zh-TW': {outfitHistory: {
    search: '搜尋外觀採購紀錄',
    placeholder: '獎勵、賽季或人形名稱',
    allCategories: '所有獎勵類別',
    fullHistory: '完整紀錄 · {pulls}',
    fullSeason: '本賽季的全部已儲存採購',
    matches: '符合條件的採購：{shown} / {total}',
  }},
}

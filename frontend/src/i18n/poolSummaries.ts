export const poolSummaryMessages = {
  en: {
    starter: {
      beginner: 'Beginner Procurement', exclusive: 'Exclusive Procurement', recorded: 'Recorded pulls',
      remaining: '{count} pulls left', oneRemaining: '{count} pull left', completed: 'Completed', uncertain: 'Pull history may be incomplete',
      firstAt: 'First 5★ at pull {count}', firstUnknown: '5★ recorded · first pull position unavailable',
      noRecordedFive: 'No 5★ recorded', rule: 'A full 50-pull run guarantees the first 5★ doll. No second guarantee.',
      selected: 'Each 5★ drop follows the selection at the time of that pull. You can change your selection.', noSelection: 'No target selection.',
      discount: 'Ten-pulls are 20% off.', costExample: 'Ten-pulls are 20% off. Five discounted ten-pulls would cost 40 tickets.',
    },
    standard: {
      rate: '50/50 win rate', attempts: '{wins} / {attempts}', winCount: '{count} wins', attemptCount: '{count} attempts', oneWin: '{count} win', oneAttempt: '{count} attempt', noAttempts: 'No classified 50/50 attempts',
      wins: 'Wins', misses: 'Misses', guaranteed: 'Guaranteed', unknown: 'Unknown', unselected: 'Unselected', beforeSelector: 'Pre-selector',
      unavailable: 'Unavailable', byTarget: 'By selected target', targetUnavailable: 'Target results unavailable',
      noTargets: 'No pulls with a known selection', partialTargets: 'Some target results are unavailable', targetId: 'Target #{id}',
    },
  },
  ja: {
    starter: {
      beginner: 'スタートダッシュ訪問', exclusive: '限定訪問', recorded: '記録済みの回数',
      remaining: '残り{count}回', oneRemaining: '残り{count}回', completed: '完了', uncertain: '訪問履歴に欠落がある可能性があります',
      firstAt: '初回の★5は{count}回目', firstUnknown: '★5の記録あり · 初回の回数は不明',
      noRecordedFive: '★5の記録なし', rule: '50回引き切るまでに最初の★5人形が確定します。2体目の確定はありません。',
      selected: '★5が出ると、その時点で選択している人形を獲得できます。選択は変更可能。', noSelection: '対象の選択なし。',
      discount: '10連は20%割引。', costExample: '10連は20%割引。割引で10連を5回引く場合、チケット40枚が必要。',
    },
    standard: {
      rate: '50/50の勝率', attempts: '{attempts}中{wins}', winCount: '{count}回的中', attemptCount: '{count}回', oneWin: '{count}回的中', oneAttempt: '{count}回', noAttempts: '判定済みの50/50なし',
      wins: '的中', misses: 'すり抜け', guaranteed: '確定', unknown: '不明', unselected: '未選択', beforeSelector: '選択機能実装前',
      unavailable: 'データなし', byTarget: '選択対象別', targetUnavailable: '選択対象別の結果を取得できません',
      noTargets: '選択対象が判明している記録なし', partialTargets: '一部の選択対象別の結果を取得できません', targetId: '対象 #{id}',
    },
  },
  kr: {
    starter: {
      beginner: '시작 발주', exclusive: '독점 발주', recorded: '기록된 발주 횟수',
      remaining: '{count}회 남음', oneRemaining: '{count}회 남음', completed: '완료', uncertain: '발주 기록이 일부 누락되었을 수 있음',
      firstAt: '첫 5★는 {count}회차', firstUnknown: '5★ 기록 있음 · 첫 획득 회차 확인 불가',
      noRecordedFive: '5★ 기록 없음', rule: '50회까지 발주하면 첫 5★ 인형을 확정 획득합니다. 두 번째 확정은 없습니다.',
      selected: '5★를 획득하면 해당 발주 시점에 선택한 인형이 나옵니다. 선택은 변경할 수 있습니다.', noSelection: '대상 선택 없음.',
      discount: '10회 발주는 20% 할인됩니다.', costExample: '10회 발주는 20% 할인됩니다. 할인된 10회 발주를 5번 하면 티켓 40장이 필요합니다.',
    },
    standard: {
      rate: '50/50 적중률', attempts: '{attempts} 중 {wins}', winCount: '{count}회 적중', attemptCount: '{count}회', oneWin: '{count}회 적중', oneAttempt: '{count}회', noAttempts: '판정된 50/50 시도 없음',
      wins: '적중', misses: '빗나감', guaranteed: '확정', unknown: '알 수 없음', unselected: '미선택', beforeSelector: '선택 기능 추가 전',
      unavailable: '확인 불가', byTarget: '선택 대상별', targetUnavailable: '대상별 결과 확인 불가',
      noTargets: '선택 대상이 확인된 기록 없음', partialTargets: '일부 대상별 결과 확인 불가', targetId: '대상 #{id}',
    },
  },
  'zh-CN': {
    starter: {
      beginner: '初始采购', exclusive: '独家采购', recorded: '已记录抽数',
      remaining: '剩余 {count} 抽', oneRemaining: '剩余 {count} 抽', completed: '已完成', uncertain: '抽卡记录可能不完整',
      firstAt: '首个 5★ 出现在第 {count} 抽', firstUnknown: '已有 5★ 记录 · 首次出货抽数未知',
      noRecordedFive: '暂无 5★ 记录', rule: '完整抽满 50 次可保底获得首个 5★ 人形。第二个无保底。',
      selected: '每次抽到 5★ 时，获得的是该次采购时选定的人形。可以更换目标。', noSelection: '无自选目标。',
      discount: '十连八折。', costExample: '十连八折。如果全程使用五次折扣十连，需 40 张采购许可。',
    },
    standard: {
      rate: '50/50 命中率', attempts: '{wins} / {attempts}', winCount: '命中 {count} 次', attemptCount: '尝试 {count} 次', oneWin: '命中 {count} 次', oneAttempt: '尝试 {count} 次', noAttempts: '暂无可判定的 50/50 尝试',
      wins: '命中', misses: '歪出', guaranteed: '保底', unknown: '未知', unselected: '未选择', beforeSelector: '自选功能上线前',
      unavailable: '无数据', byTarget: '按自选目标查看', targetUnavailable: '暂无目标结果数据',
      noTargets: '暂无已知自选目标的记录', partialTargets: '部分目标结果缺失', targetId: '目标 #{id}',
    },
  },
  'zh-TW': {
    starter: {
      beginner: '初始採購', exclusive: '獨家採購', recorded: '已記錄抽數',
      remaining: '剩餘 {count} 抽', oneRemaining: '剩餘 {count} 抽', completed: '已完成', uncertain: '抽卡紀錄可能不完整',
      firstAt: '首個 5★ 出現在第 {count} 抽', firstUnknown: '已有 5★ 紀錄 · 首次獲得抽數未知',
      noRecordedFive: '暫無 5★ 紀錄', rule: '完整抽滿 50 次可保底獲得首個 5★ 人形。第二個無保底。',
      selected: '每次抽到 5★ 時，獲得的是該次採購時選定的人形。可以更換目標。', noSelection: '無自選目標。',
      discount: '十連八折。', costExample: '十連八折。如果全程使用五次折扣十連，需 40 張採購許可。',
    },
    standard: {
      rate: '50/50 命中率', attempts: '{wins} / {attempts}', winCount: '命中 {count} 次', attemptCount: '嘗試 {count} 次', oneWin: '命中 {count} 次', oneAttempt: '嘗試 {count} 次', noAttempts: '暫無可判定的 50/50 嘗試',
      wins: '命中', misses: '歪出', guaranteed: '保底', unknown: '未知', unselected: '未選擇', beforeSelector: '自選功能上線前',
      unavailable: '無資料', byTarget: '依自選目標查看', targetUnavailable: '暫無目標結果資料',
      noTargets: '暫無已知自選目標的紀錄', partialTargets: '部分目標結果缺漏', targetId: '目標 #{id}',
    },
  },
}

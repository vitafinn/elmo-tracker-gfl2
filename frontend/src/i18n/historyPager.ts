const en = {
  top: 'History pagination', bottom: 'History pagination below results',
  previous: 'Previous page', next: 'Next page', page: 'Page {page}', status: 'Page {page} of {pages}',
  jump: 'Page number', go: 'Go', size: 'Per page',
  loadMore: 'Load more', retryMore: 'Retry loading more', loadMoreFailed: 'Could not load more records.',
}

export const historyPagerMessages: Record<string, typeof en> = {
  en,
  ja: {
    top: '履歴のページ切り替え', bottom: '履歴の下部にあるページ切り替え',
    previous: '前のページ', next: '次のページ', page: '{page}ページ', status: '{pages}ページ中 {page}ページ目',
    jump: 'ページ番号', go: '移動', size: '1ページの件数',
    loadMore: 'さらに表示', retryMore: '追加読み込みを再試行', loadMoreFailed: '履歴を追加で読み込めませんでした。',
  },
  kr: {
    top: '기록 페이지 이동', bottom: '기록 하단 페이지 이동',
    previous: '이전 페이지', next: '다음 페이지', page: '{page}페이지', status: '총 {pages}페이지 중 {page}페이지',
    jump: '페이지 번호', go: '이동', size: '페이지당 항목',
    loadMore: '더 보기', retryMore: '추가 로드 다시 시도', loadMoreFailed: '기록을 더 불러오지 못했습니다.',
  },
  'zh-CN': {
    top: '历史记录分页', bottom: '历史记录底部分页',
    previous: '上一页', next: '下一页', page: '第 {page} 页', status: '第 {page} 页，共 {pages} 页',
    jump: '页码', go: '跳转', size: '每页条数',
    loadMore: '加载更多', retryMore: '重试加载更多', loadMoreFailed: '无法加载更多记录。',
  },
  'zh-TW': {
    top: '歷史紀錄分頁', bottom: '歷史紀錄底部分頁',
    previous: '上一頁', next: '下一頁', page: '第 {page} 頁', status: '第 {page} 頁，共 {pages} 頁',
    jump: '頁碼', go: '前往', size: '每頁筆數',
    loadMore: '載入更多', retryMore: '重試載入更多', loadMoreFailed: '無法載入更多記錄。',
  },
}

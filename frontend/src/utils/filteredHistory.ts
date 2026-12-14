import {ExportFilteredHistoryCSV, GetFilteredHistory} from '../../wailsjs/go/handler/App'
import type {handler} from '../../wailsjs/go/models'
import {localDate} from './mysteryBoxRange'

export type HistoryFilter = handler.HistoryFilter
export type HistoryPull = handler.HistoryPull
export const getFilteredHistory = GetFilteredHistory
export const exportFilteredHistory = ExportFilteredHistoryCSV

export function historyDateBounds(from: string, through: string) {
  const start = localDate(from)
  const last = localDate(through)
  if ((from && !start) || (through && !last) || (start && last && start > last)) return
  if (last) {
    last.setDate(last.getDate() + 1)
    last.setHours(0, 0, 0, 0)
  }
  return {
    startInclusive: start ? start.getTime() / 1000 : 0,
    endExclusive: last ? last.getTime() / 1000 : 0,
  }
}

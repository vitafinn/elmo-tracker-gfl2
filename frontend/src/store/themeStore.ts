import {defineStore} from 'pinia'
import {ref} from 'vue'

export const appearanceModes = ['slate', 'jade', 'contrast'] as const
type Appearance = typeof appearanceModes[number]
const defaultAppearance: Appearance = 'slate'
const getAppearance = (mode: string | null): Appearance => appearanceModes.find(option => option === mode) ?? defaultAppearance

export const useThemeStore = defineStore('theme', () => {
  const gradientFrom=ref(localStorage.getItem('themeFrom') || '#18212d')
  const gradientTo=ref(localStorage.getItem('themeTo') || '#18212d')
  const appearance=ref(getAppearance(localStorage.getItem('appearance')))
  const textSize=ref(localStorage.getItem('textSize') === 'large' ? 'large' : 'comfortable')
  const hideUnusedPools=ref(localStorage.getItem('hideUnusedPools') !== 'false')
  const updateHideUnusedPools=(hide:boolean)=>{
    localStorage.setItem('hideUnusedPools', String(hide))
    hideUnusedPools.value=hide
  }
  const apply=()=>{
    const root=document.documentElement
    root.dataset.appearance=appearance.value
    root.style.setProperty('--text-scale',textSize.value === 'large' ? '1.15' : '1')
    root.style.setProperty('--theme-from',gradientFrom.value)
    root.style.setProperty('--theme-to',gradientTo.value)
  }
  const updateAppearance=(mode:string,size:string)=>{
    appearance.value=getAppearance(mode)
    textSize.value=size === 'large' ? 'large' : 'comfortable'
    localStorage.setItem('appearance',appearance.value)
    localStorage.setItem('textSize',textSize.value)
    apply()
  }
  const updateTheme=(from:string,to:string)=>{
    gradientFrom.value=from;gradientTo.value=to
    localStorage.setItem('themeFrom',from);localStorage.setItem('themeTo',to);apply()
  }
  apply()
  return {gradientFrom,gradientTo,appearance,textSize,hideUnusedPools,updateTheme,updateAppearance,updateHideUnusedPools}
})

import { defineStore } from 'pinia'
import { ref } from 'vue'
import api from '@/api'

export const useSiteStore = defineStore('site', () => {
  const sitename = ref('100ACG')
  const sitedesc = ref('')
  const github = ref('')
  const about = ref('')
  const loaded = ref(false)

  async function load() {
    if (loaded.value) return
    try {
      const data = await api.siteInfo()
      if (data) {
        sitename.value = data.sitename || '100ACG'
        sitedesc.value = data.sitedesc || ''
        github.value = data.github || ''
        about.value = data.about || ''
        document.title = sitename.value
      }
    } catch (e) { /* 忽略,用默认值 */ }
    loaded.value = true
  }

  return { sitename, sitedesc, github, about, loaded, load }
})

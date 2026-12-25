// 100ACG 全站节日氛围自动引擎
// 按真实本地日期自动切换，支持 ?festival=<id> 实时预览任意节日。

// 农历正月初一（春节）对应公历日期（2024–2040）
const SPRING_FESTIVAL_DATES = {
  2024: [2, 10],
  2025: [1, 29],
  2026: [2, 17],
  2027: [2, 6],
  2028: [1, 26],
  2029: [2, 13],
  2030: [2, 3],
  2031: [1, 23],
  2032: [2, 11],
  2033: [1, 31],
  2034: [2, 19],
  2035: [2, 8],
  2036: [1, 28],
  2037: [2, 15],
  2038: [2, 4],
  2039: [1, 24],
  2040: [2, 12],
}

export const FESTIVALS = {
  newyear: {
    id: 'newyear',
    name: '元旦快乐',
    bannerText: '✨ 2027 元旦快乐！新的一年继续一起保持 100℃ 的热爱 ✨',
    cornerLeft: '🎆',
    cornerRight: '🥂',
    badge: '元旦',
    accent: '#6366f1',
    waveColor: 'rgba(99, 102, 241, 0.50)',
    waveColor2: 'rgba(236, 72, 153, 0.36)',
    waveFloats: ['🎆', '🥂', '✨', '🎉', '⭐', '🎊'],
    bannerBg: 'linear-gradient(90deg, #6366f1 0%, #8b5cf6 50%, #ec4899 100%)',
    particles: ['✨', '🎉', '⭐', '🎊', '🌟'],
    particleCount: 18,
  },
  spring: {
    id: 'spring',
    name: '春节',
    bannerText: '🏮 新春大吉！100ACG 祝各位社员马年/新年快乐，万事顺遂，欧气满满 🧧',
    cornerLeft: '🏮',
    cornerRight: '🧧',
    badge: '春节',
    accent: '#dc2626',
    waveColor: 'rgba(220, 38, 38, 0.52)',
    waveColor2: 'rgba(245, 158, 11, 0.42)',
    waveFloats: ['🏮', '🧧', '✨', '🧨', '🏮', '🎊'],
    bannerBg: 'linear-gradient(90deg, #b91c1c 0%, #dc2626 48%, #f59e0b 100%)',
    particles: ['🧧', '✨', '🌸', '🎊', '福'],
    particleCount: 20,
  },
  fff: {
    id: 'fff',
    name: 'FFF团烧烤节',
    bannerText: '🔥 2·14 FFF 团烧烤节！异端审问官就位，今晚一起吃烧烤吧 🔥',
    cornerLeft: '🔥',
    cornerRight: '🍢',
    badge: 'FFF',
    accent: '#ea580c',
    waveColor: 'rgba(234, 88, 12, 0.55)',
    waveColor2: 'rgba(245, 158, 11, 0.42)',
    waveFloats: ['🔥', '🍢', '💥', '🔥', '🍢', '✨'],
    bannerBg: 'linear-gradient(90deg, #9a3412 0%, #ea580c 50%, #f59e0b 100%)',
    particles: ['🔥', '✨', '🍢', '💥', 'F'],
    particleCount: 18,
  },
  cat: {
    id: 'cat',
    name: '猫之日',
    bannerText: '🐾 2·22 猫之日！喵喵喵~ 今天每位社员都是尊贵的猫主子 🐱',
    cornerLeft: '🐱',
    cornerRight: '🐾',
    badge: '猫之日',
    accent: '#ec4899',
    waveColor: 'rgba(244, 114, 182, 0.52)',
    waveColor2: 'rgba(192, 132, 252, 0.40)',
    waveFloats: ['🐱', '🐾', '🐟', '💗', '🐾', '🐱'],
    bannerBg: 'linear-gradient(90deg, #f472b6 0%, #ec4899 50%, #a855f7 100%)',
    particles: ['🐾', '🐱', '💗', '🐟', '✨'],
    particleCount: 18,
  },
  children: {
    id: 'children',
    name: '儿童节',
    bannerText: '🎈 六一儿童节快乐！只要内心还住着中二少年，今天就是我们的节日 🍭',
    cornerLeft: '🎈',
    cornerRight: '🧸',
    badge: '儿童节',
    accent: '#06b6d4',
    waveColor: 'rgba(56, 189, 248, 0.52)',
    waveColor2: 'rgba(244, 114, 182, 0.40)',
    waveFloats: ['🎈', '🧸', '🍭', '🫧', '🎨', '⭐'],
    bannerBg: 'linear-gradient(90deg, #06b6d4 0%, #38bdf8 40%, #f472b6 100%)',
    particles: ['🎈', '🍭', '⭐', '🫧', '🎨'],
    particleCount: 20,
  },
  national: {
    id: 'national',
    name: '国庆节',
    bannerText: '🇨🇳 欢度国庆！假期追番、逛展、摸鱼、创作样样开心 ✨',
    cornerLeft: '🎉',
    cornerRight: '🌟',
    badge: '国庆',
    accent: '#e11d48',
    waveColor: 'rgba(225, 29, 72, 0.50)',
    waveColor2: 'rgba(245, 158, 11, 0.42)',
    waveFloats: ['🎉', '🌟', '✨', '🎊', '🌟', '🎉'],
    bannerBg: 'linear-gradient(90deg, #be123c 0%, #e11d48 52%, #f59e0b 100%)',
    particles: ['✨', '🌟', '🎉', '⭐', '🎊'],
    particleCount: 18,
  },
  moe: {
    id: 'moe',
    name: '萌节',
    bannerText: '🎀 10·10 萌节快乐！卖萌无罪，全员可爱浓度 100% 爆表 💖',
    cornerLeft: '🎀',
    cornerRight: '🌸',
    badge: '萌节',
    accent: '#ec4899',
    waveColor: 'rgba(251, 113, 133, 0.52)',
    waveColor2: 'rgba(192, 132, 252, 0.40)',
    waveFloats: ['🎀', '🌸', '💖', '🍓', '🌸', '✨'],
    bannerBg: 'linear-gradient(90deg, #fb7185 0%, #f472b6 50%, #c084fc 100%)',
    particles: ['🌸', '💖', '🎀', '✨', '萌'],
    particleCount: 22,
  },
  halloween: {
    id: 'halloween',
    name: '万圣节',
    bannerText: '🎃 不给糖就捣蛋！100ACG 万圣夜百鬼夜行中 👻',
    cornerLeft: '🎃',
    cornerRight: '👻',
    badge: '万圣节',
    accent: '#7c3aed',
    waveColor: 'rgba(124, 58, 237, 0.52)',
    waveColor2: 'rgba(234, 88, 12, 0.42)',
    waveFloats: ['🎃', '👻', '🦇', '🍬', '🕸️', '🌙'],
    bannerBg: 'linear-gradient(90deg, #3b0764 0%, #6d28d9 52%, #ea580c 100%)',
    particles: ['🎃', '👻', '🦇', '🍬', '🕸️'],
    particleCount: 18,
  },
  christmas: {
    id: 'christmas',
    name: '圣诞节',
    bannerText: '🎄 Merry Christmas！圣诞快乐，愿今年的礼物箱里装满喜欢的周边与好心情 🎁',
    cornerLeft: '🎄',
    cornerRight: '🎅',
    badge: '圣诞节',
    accent: '#15803d',
    waveColor: 'rgba(22, 163, 74, 0.52)',
    waveColor2: 'rgba(220, 38, 38, 0.42)',
    waveFloats: ['🎄', '🎅', '🎁', '⛄', '🔔', '❄'],
    bannerBg: 'linear-gradient(90deg, #166534 0%, #dc2626 52%, #15803d 100%)',
    particles: ['❄', '🎄', '✨', '🎁', '🔔'],
    particleCount: 22,
  },
}

function dayStart(d) {
  return new Date(d.getFullYear(), d.getMonth(), d.getDate())
}

function isInDayRange(now, startDate, endDate) {
  const t = dayStart(now).getTime()
  return t >= dayStart(startDate).getTime() && t <= dayStart(endDate).getTime()
}

export function getActiveFestival(now = new Date(), search = '') {
  // 支持 URL 参数预览：?festival=christmas
  if (search) {
    try {
      const params = new URLSearchParams(search)
      const override = (params.get('festival') || '').toLowerCase().trim()
      if (override === 'none' || override === 'off') return null
      if (FESTIVALS[override]) return FESTIVALS[override]
    } catch (e) { /* ignore */ }
  }

  const y = now.getFullYear()
  const m = now.getMonth() + 1
  const d = now.getDate()

  // 1. 春节（除夕 ~ 正月初七，共 8 天）
  for (const year of [y, y + 1]) {
    const sf = SPRING_FESTIVAL_DATES[year]
    if (!sf) continue
    const cny = new Date(year, sf[0] - 1, sf[1])
    const start = new Date(cny.getTime() - 1 * 86400000) // 除夕
    const end = new Date(cny.getTime() + 6 * 86400000)   // 正月初七
    if (isInDayRange(now, start, end)) {
      return {
        ...FESTIVALS.spring,
        bannerText: `🏮 新春大吉！100ACG 祝各位社员 ${year} 春节快乐，万事顺遂，欧气满满 🧧`,
      }
    }
  }

  // 2. 元旦（1/1 ~ 1/3，3 天）
  if (m === 1 && d >= 1 && d <= 3) {
    return {
      ...FESTIVALS.newyear,
      bannerText: `✨ ${y} 元旦快乐！新的一年继续一起保持 100℃ 的热爱 ✨`,
    }
  }

  // 3. FFF 团烧烤节（2/14，1 天）
  if (m === 2 && d === 14) return FESTIVALS.fff

  // 4. 猫之日（2/22，1 天）
  if (m === 2 && d === 22) return FESTIVALS.cat

  // 5. 儿童节（6/1，1 天）
  if (m === 6 && d === 1) return FESTIVALS.children

  // 6. 国庆节（10/1 ~ 10/7，7 天）
  if (m === 10 && d >= 1 && d <= 7) return FESTIVALS.national

  // 7. 萌节（10/10，1 天）
  if (m === 10 && d === 10) return FESTIVALS.moe

  // 8. 万圣节（10/30 ~ 11/1，3 天）
  if ((m === 10 && d >= 30) || (m === 11 && d === 1)) return FESTIVALS.halloween

  // 9. 圣诞节（12/24 ~ 12/26，3 天）
  if (m === 12 && d >= 24 && d <= 26) return FESTIVALS.christmas

  return null
}

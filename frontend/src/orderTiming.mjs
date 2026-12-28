// Display the same Beijing calendar used by order filters. Never interpret a
// timestamp without a specified offset using the operator's local time zone.
export const applicationTime = (value, locale) => {
  if (typeof value !== 'string' || !/T.*(?:Z|[+-]\d\d:\d\d)$/.test(value)) return '—'
  const date = new Date(value)
  if (!Number.isFinite(date.getTime())) return '—'
  return new Intl.DateTimeFormat(locale, {
    timeZone: 'Asia/Shanghai', year:'numeric', month:'2-digit', day:'2-digit',
    hour:'2-digit', minute:'2-digit', hourCycle:'h23'
  }).format(date)
}

// A snapshot from the server clock; compact units remain readable on phones.
export const waitingTime = (seconds, t) => {
  if (!Number.isSafeInteger(seconds) || seconds < 0) return '—'
  const minutes = Math.floor(seconds / 60)
  if (minutes < 1) return t('不足 1 分钟')
  if (minutes < 60) return t('{n} 分钟', {n:minutes})
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return t('{h} 小时 {m} 分钟', {h:hours,m:minutes%60})
  return t('{d} 天 {h} 小时', {d:Math.floor(hours/24),h:hours%24})
}

// The orders API interprets dates as Beijing calendar days.
const beijing = new Intl.DateTimeFormat('en-CA', {
  timeZone: 'Asia/Shanghai', year: 'numeric', month: '2-digit', day: '2-digit',
})
export function recentBeijingDates(days, now = new Date()) {
  const {year, month, day} = Object.fromEntries(beijing.formatToParts(now).map(part => [part.type, part.value]))
  const end = new Date(Date.UTC(Number(year), Number(month) - 1, Number(day)))
  const start = new Date(end)
  start.setUTCDate(start.getUTCDate() - days + 1)
  return {from: start.toISOString().slice(0, 10), to: end.toISOString().slice(0, 10)}
}

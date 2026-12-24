const zone = 'Europe/Moscow'
const dateFormat = new Intl.DateTimeFormat('ru', { day: 'numeric', month: 'long', weekday: 'long', timeZone: zone })
const timeFormat = new Intl.DateTimeFormat('ru', { hour: '2-digit', minute: '2-digit', timeZone: zone })
const isoFormat = new Intl.DateTimeFormat('sv-SE', { timeZone: zone })

export const dayKey = (iso: string) => isoFormat.format(new Date(iso))
export const time = (iso: string) => timeFormat.format(new Date(iso))
export const capitalize = (s: string) => s.charAt(0).toUpperCase() + s.slice(1)
export const date = (iso: string) => capitalize(dateFormat.format(new Date(iso)))
export const interval = (iso: string) => time(iso) + '–' + time(new Date(Date.parse(iso) + 3600000).toISOString())
export function places(count: number) {
  if (count % 100 >= 11 && count % 100 <= 14) return count + ' мест'
  if (count % 10 === 1) return count + ' место'
  if ([2, 3, 4].includes(count % 10)) return count + ' места'
  return count + ' мест'
}

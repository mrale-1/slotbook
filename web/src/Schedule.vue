<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { Check, ChevronDown, Clock3, Copy, ExternalLink, Link2, Plus, UserRound, UsersRound, X } from '@lucide/vue'
import { api, message, session, type Calendar } from './api'

const initial = session.value.calendar
const business = ref(initial?.business ?? '')
const group = ref((initial?.capacity ?? 1) > 1)
const capacity = ref(initial && initial.capacity > 1 ? initial.capacity : 6)
type Interval = { start: number; end: number }
const weekdays = ['Понедельник', 'Вторник', 'Среда', 'Четверг', 'Пятница', 'Суббота', 'Воскресенье']
const days = ref(weekdays.map((name, i) => {
  const intervals = (initial?.hours ?? []).filter(h => h.day === i + 1).map(({ start, end }) => ({ start, end }))
  return {
    name, day: i + 1, active: initial?.hours.length ? intervals.length > 0 : i < 5,
    intervals: intervals.length ? intervals : [{ start: 540, end: 1080 }],
  }
}))
const published = computed(() => !!session.value.calendar?.hours.length)
const link = computed(() => published.value ? location.origin + '/c/' + session.value.calendar!.slug : '')
const values = computed(() => ({
  business: business.value,
  capacity: group.value ? capacity.value : 1,
  hours: days.value.filter(d => d.active).flatMap(d => d.intervals.map(h => ({ day: d.day, ...h }))),
}))
const saved = ref(published.value ? JSON.stringify(values.value) : '')
const dirty = computed(() => saved.value !== JSON.stringify(values.value))
const starts = Array.from({ length: 47 }, (_, i) => i * 30)
const error = ref('')
const busy = ref(false)
const notice = ref('')
const copyFailed = ref(false)
const shareButton = ref<HTMLButtonElement>()
let timer = 0

function flash(text: string) {
  clearTimeout(timer)
  notice.value = text
  timer = window.setTimeout(() => { notice.value = '' }, 3200)
}

function clock(n: number) {
  return String(Math.floor(n / 60)).padStart(2, '0') + (n % 60 === 0 ? ':00' : ':30')
}

function startOptions(intervals: Interval[], index: number) {
  const min = intervals[index - 1]?.end ?? 0
  const max = intervals[index + 1]?.start ?? 1440
  return starts.filter(n => n >= min && n + 60 <= max)
}

function fixEnd(h: Interval) {
  const hours = Math.max(1, Math.floor((h.end - h.start) / 60))
  h.end = h.start + hours * 60
}

function gap(intervals: Interval[]) {
  // Prefer adding after the last interval, then try gaps earlier in the day.
  for (let i = intervals.length; i >= 0; i--) {
    const from = intervals[i - 1]?.end ?? 0
    const to = intervals[i]?.start ?? 1440
    if (to - from < 60) continue
    const start = from + (to - from >= 120 ? 60 : 0)
    const hours = Math.min(4, Math.floor((to - start) / 60))
    return { i, start, end: start + hours * 60 }
  }
}

function addInterval(intervals: Interval[]) {
  const free = gap(intervals)
  if (free) intervals.splice(free.i, 0, { start: free.start, end: free.end })
}

function applyHours(d: typeof days.value[number]) {
  for (const other of days.value) {
    if (other.active && other !== d) other.intervals = d.intervals.map(h => ({ ...h }))
  }
  flash('Часы скопированы на все рабочие дни')
}

async function copyLink() {
  try {
    await navigator.clipboard.writeText(link.value)
    flash('Ссылка скопирована')
  } catch {
    copyFailed.value = true
  }
}

async function save() {
  if (busy.value || !dirty.value) return
  const body = values.value
  const first = !published.value
  error.value = ''
  if (!body.hours.length) {
    error.value = 'Выберите хотя бы один рабочий день.'
    return
  }
  busy.value = true
  try {
    session.value.calendar = await api<Calendar>('/schedule', 'PUT', body)
    saved.value = JSON.stringify(body)
    if (first) {
      await nextTick()
      window.scrollTo(0, 0)
      shareButton.value?.focus({ preventScroll: true })
    }
    flash(first ? 'Календарь опубликован' : 'Изменения сохранены')
  } catch (e) {
    error.value = message(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <main class="workspace">
    <div class="page-title">
      <h1>Расписание</h1>
      <div v-if="published" class="share">
        <a class="secondary" :href="link" target="_blank" rel="noopener">Открыть <ExternalLink /></a>
        <button ref="shareButton" class="primary" type="button" @click="copyLink"><Link2 /> Скопировать ссылку</button>
      </div>
    </div>
    <label v-if="copyFailed" class="copy-field">Скопируйте ссылку для клиентов
      <input :value="link" readonly @focus="($event.target as HTMLInputElement).select()" />
    </label>
    <form class="schedule" @submit.prevent="save">
      <section>
        <div class="time-title">
          <h2>Рабочие часы</h2>
          <span class="muted">Москва, UTC+3</span>
        </div>
        <div v-for="d in days" :key="d.day" class="day">
          <label class="toggle">
            <input v-model="d.active" type="checkbox" role="switch" />
            <span class="switch"></span>{{ d.name }}
          </label>
          <template v-if="d.active">
            <div class="intervals">
              <div v-for="(h, index) in d.intervals" :key="index" class="hours">
                <label class="select">
                  <select v-model="h.start" :aria-label="d.name + ', начало ' + (index + 1)" @change="fixEnd(h)">
                    <option v-for="n in startOptions(d.intervals, index)" :key="n" :value="n">{{ clock(n) }}</option>
                  </select>
                  <ChevronDown />
                </label>
                <span>–</span>
                <label class="select">
                  <select v-model="h.end" :aria-label="d.name + ', конец ' + (index + 1)">
                    <option v-for="i in Math.floor(((d.intervals[index + 1]?.start ?? 1440) - h.start) / 60)"
                            :key="i" :value="h.start + i * 60">{{ clock(h.start + i * 60) }}</option>
                  </select>
                  <ChevronDown />
                </label>
                <button v-if="d.intervals.length > 1" type="button" class="icon" title="Удалить интервал"
                        :aria-label="d.name + ', удалить интервал ' + (index + 1)" @click="d.intervals.splice(index, 1)"><X /></button>
              </div>
            </div>
            <div class="day-tools">
              <button type="button" class="icon" title="Добавить интервал" :disabled="!gap(d.intervals)"
                      :aria-label="d.name + ', добавить интервал'" @click="addInterval(d.intervals)"><Plus /></button>
              <button type="button" class="icon" title="Применить ко всем рабочим дням"
                      :aria-label="d.name + ', применить часы ко всем рабочим дням'" @click="applyHours(d)"><Copy /></button>
            </div>
          </template>
          <span v-else class="muted">Выходной</span>
        </div>
      </section>
      <section class="settings">
        <h2>Параметры записи</h2>
        <label>Название бизнеса <span class="optional">необязательно</span>
          <input v-model.trim="business" maxlength="90" placeholder="Например, студия йоги" />
        </label>
        <fieldset>
          <legend>Формат</legend>
          <div class="choices">
            <label><input v-model="group" type="radio" name="format" :value="false" /><UserRound />Индивидуально</label>
            <label><input v-model="group" type="radio" name="format" :value="true" /><UsersRound />В группе</label>
          </div>
        </fieldset>
        <label v-if="group" class="limit">Мест в группе
          <input v-model.number="capacity" type="number" min="2" max="100" required />
        </label>
        <p class="duration"><Clock3 /> Длительность <b>60 минут</b></p>
        <p v-if="error" role="alert" class="error">{{ error }}</p>
        <button class="wide" :class="published && !dirty ? 'secondary' : 'primary'" :disabled="busy || !dirty">
          {{ busy ? 'Сохраняем…' : published ? 'Сохранить изменения' : 'Опубликовать расписание' }}
        </button>
      </section>
    </form>
    <div role="status"><div v-if="notice" class="toast"><Check />{{ notice }}</div></div>
  </main>
</template>

<style scoped>
.share, .day-tools, .time-title, .hours, .duration, .choices, .toggle, .limit {
  display: flex;
  align-items: center;
}
.share { gap: 10px }
.share > * { min-height: 42px; font-size: 14px; padding: 0 16px }
.copy-field { margin-bottom: 24px }
.schedule { display: grid; grid-template-columns: 1.28fr 1fr; gap: clamp(32px, 5vw, 72px); align-items: start }
.time-title { justify-content: space-between; margin-bottom: 18px }
.day { display: grid; grid-template-columns: 1fr 239px 72px; column-gap: 6px; align-items: start; padding: 11px 0; border-bottom: 1px solid var(--line) }
.day:last-child { border: 0 }
.day > .muted { font-size: 15px; line-height: 40px }
.day-tools { min-height: 40px }
.intervals { display: grid; gap: 7px }
.toggle { flex: 1; position: relative; gap: 14px; cursor: pointer; min-height: 40px; font-size: 15px }
.toggle input, .choices input { position: absolute; width: 1px; height: 1px; margin: 0; opacity: 0 }
.switch { display: block; background: #bec4d0; width: 36px; height: 21px; border-radius: 12px; padding: 3px; flex-shrink: 0 }
.switch::before { content: ''; display: block; width: 15px; height: 15px; border-radius: 50%; background: white; transition: transform .15s }
input:checked + .switch { background: var(--blue) }
input:checked + .switch::before { transform: translateX(15px) }
input:focus-visible + .switch, .choices label:has(:focus-visible) { outline: 3px solid var(--blue); outline-offset: 3px }
.hours { gap: 7px; color: var(--muted); min-height: 40px }
.select { position: relative }
.select svg { position: absolute; width: 15px; top: 50%; right: 9px; transform: translateY(-50%); pointer-events: none }
select { width: 88px; padding: 0 24px 0 12px; height: 38px; appearance: none; font-size: 15px; cursor: pointer; font-variant-numeric: tabular-nums }
.settings { display: grid; gap: 24px; padding-left: clamp(30px, 5vw, 66px); border-left: 1px solid var(--line) }
.settings h2 { margin-bottom: 4px }
.choices { gap: 6px; margin-top: 8px; border-radius: 11px; background: var(--wash); padding: 4px }
.choices label { display: flex; padding: 0 12px; gap: 7px; justify-content: center; cursor: pointer; flex: 1; align-items: center; height: 40px; color: var(--muted); border-radius: 8px; white-space: nowrap }
.choices label:has(:checked) { background: white; color: var(--ink); box-shadow: 0 1px 5px #1e294425 }
.limit { justify-content: space-between }
.limit input { width: 88px; margin: 0; height: 40px }
.duration { gap: 9px; font-size: 15px; color: var(--muted); margin: 4px 0 8px }
.duration b { color: var(--ink); margin-left: auto; font-weight: 550 }
@media (max-width: 930px) {
  .workspace { max-width: 640px }
  .schedule { grid-template-columns: 1fr }
  .settings { padding: 28px 0 0; border-left: 0; border-top: 1px solid var(--line) }
}
@media (min-width: 931px) and (max-width: 1040px), (min-width: 541px) and (max-width: 560px) {
  .day { grid-template-columns: 1fr 216px 64px }
  .toggle { gap: 8px; font-size: 14px }
  .day .icon { width: 32px }
  select { width: 78px; padding-left: 9px }
  .select svg { right: 6px }
}
@media (max-width: 540px) {
  .toggle { gap: 8px; font-size: 14px }
  .switch { width: 31px; height: 19px }
  .switch::before { width: 13px; height: 13px }
  input:checked + .switch::before { transform: translateX(12px) }
  .day { grid-template-columns: 1fr 197px 64px; column-gap: 3px; padding: 8px 0 }
  .day > .muted { font-size: 14px }
  .hours { gap: 5px }
  .day .icon { width: 32px }
  .select svg { right: 3px; width: 14px }
  select { padding: 0 16px 0 7px; width: 70px; font-size: 14px }
  .choices label { padding: 0 5px; font-size: 13px; gap: 5px }
  .share { width: 100% }
  .share .primary { flex: 1 }
  .share > * { padding: 0 10px; font-size: 13px }
}
@media (max-width: 450px) {
  .day { grid-template-columns: 1fr auto; row-gap: 5px; padding: 9px 0 12px }
  .day-tools { grid-area: 1 / 2 }
  .day .icon { width: 38px }
  .intervals { grid-column: 1 / -1 }
  .hours { gap: 10px }
  .select { flex: 1 }
  select { width: 100%; padding-left: 14px; font-size: 16px; height: 42px }
  .select svg { right: 12px }
}
@media (max-width: 375px) {
  .share svg { display: none }
}
</style>

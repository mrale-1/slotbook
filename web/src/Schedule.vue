<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { Check, ChevronDown, Clock3, Copy, ExternalLink, Link2, UserRound, UsersRound } from '@lucide/vue'
import { api, message, session, type Calendar } from './api'

const initial = session.value.calendar
const business = ref(initial?.business ?? '')
const group = ref((initial?.capacity ?? 1) > 1)
const capacity = ref(initial && initial.capacity > 1 ? initial.capacity : 6)
const days = ref(['Понедельник','Вторник','Среда','Четверг','Пятница','Суббота','Воскресенье'].map((name, i) => {
  const hours = initial?.hours.find(h => h.day === i + 1)
  return {
    name, day: i + 1, active: initial?.hours.length ? !!hours : i < 5,
    start: hours?.start ?? 540, end: hours?.end ?? 1080,
  }
}))
const published = computed(() => !!session.value.calendar?.hours.length)
const link = computed(() => published.value ? location.origin + '/c/' + session.value.calendar!.slug : '')
const values = computed(() => ({
  business: business.value,
  capacity: group.value ? capacity.value : 1,
  hours: days.value.filter(d => d.active).map(({ day, start, end }) => ({ day, start, end })),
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

function fixEnd(d: typeof days.value[number]) {
  const hours = Math.max(1, Math.floor((d.end - d.start) / 60))
  d.end = d.start + hours * 60
}

function applyHours(d: typeof days.value[number]) {
  for (const other of days.value) {
    if (other.active) {
      other.start = d.start
      other.end = d.end
    }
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
            <div class="hours">
              <label class="select">
                <select v-model="d.start" :aria-label="d.name + ', начало'" @change="fixEnd(d)">
                  <option v-for="n in starts" :key="n" :value="n">{{ clock(n) }}</option>
                </select>
                <ChevronDown />
              </label>
              <span>–</span>
              <label class="select">
                <select v-model="d.end" :aria-label="d.name + ', конец'">
                  <option v-for="i in Math.floor((1440-d.start)/60)" :key="i" :value="d.start + i*60">{{ clock(d.start + i*60) }}</option>
                </select>
                <ChevronDown />
              </label>
            </div>
            <button type="button" class="icon" title="Применить ко всем рабочим дням"
                    :aria-label="d.name + ', применить часы ко всем рабочим дням'" @click="applyHours(d)"><Copy /></button>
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
.share, .day, .time-title, .hours, .duration, .choices, .toggle, .limit {
  display: flex;
  align-items: center;
}
.share { gap: 10px }
.share > * { min-height: 42px; font-size: 14px; padding: 0 16px }
.copy-field { margin-bottom: 24px }
.schedule { display: grid; grid-template-columns: 1.28fr 1fr; gap: clamp(32px, 5vw, 72px); align-items: start }
.time-title { justify-content: space-between; margin-bottom: 18px }
.day { gap: 12px; min-height: 64px; border-bottom: 1px solid var(--line) }
.day:last-child { border: 0 }
.day > .muted { width: 252px; font-size: 15px }
.toggle { flex: 1; position: relative; gap: 14px; cursor: pointer; min-height: 40px; font-size: 15px }
.toggle input, .choices input { position: absolute; width: 1px; height: 1px; margin: 0; opacity: 0 }
.switch { display: block; background: #bec4d0; width: 36px; height: 21px; border-radius: 12px; padding: 3px; flex-shrink: 0 }
.switch::before { content: ''; display: block; width: 15px; height: 15px; border-radius: 50%; background: white; transition: transform .15s }
input:checked + .switch { background: var(--blue) }
input:checked + .switch::before { transform: translateX(15px) }
input:focus-visible + .switch, .choices label:has(:focus-visible) { outline: 3px solid var(--blue); outline-offset: 3px }
.hours { gap: 10px; color: var(--muted) }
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
@media (max-width: 540px) {
  .toggle { gap: 8px; font-size: 14px }
  .switch { width: 31px; height: 19px }
  .switch::before { width: 13px; height: 13px }
  input:checked + .switch::before { transform: translateX(12px) }
  .day { min-height: 56px; gap: 5px }
  .day > .muted { width: 195px; font-size: 14px }
  .hours { gap: 5px }
  .day .icon { width: 30px }
  .select svg { right: 3px; width: 14px }
  select { padding: 0 16px 0 7px; width: 70px; font-size: 14px }
  .choices label { padding: 0 5px; font-size: 13px; gap: 5px }
  .share { width: 100% }
  .share .primary { flex: 1 }
  .share > * { padding: 0 10px; font-size: 13px }
}
@media (max-width: 375px) {
  .day .icon { display: none }
  .day > .muted { width: 152px }
  .toggle { font-size: 13px; gap: 5px }
  .share svg { display: none }
}
</style>

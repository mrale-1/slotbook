<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ArrowLeft, CalendarDays, Check, Clock3, Globe2, UserRound, UsersRound } from '@lucide/vue'
import { api, ApiError, message, session, type Session } from './api'
import { date, dayKey, interval, places, time } from './format'
import IdentityForm from './IdentityForm.vue'
import MonthView from './MonthView.vue'

const props = defineProps<{ slug: string }>()
interface Slot {
  startsAt: string
  remaining: number
}
interface PublicCalendar {
  name: string
  business: string
  capacity: number
  slots: Slot[]
  today: string
}

const path = '/calendars/' + encodeURIComponent(props.slug)
const calendar = ref<PublicCalendar>()
const selected = ref('')
const start = ref('')
const done = ref(false)
const changeUser = ref(false)
const error = ref('')
const busy = ref(false)
const user = computed(() => session.value.user)
const days = computed(() => {
  const grouped = new Map<string, Slot[]>()
  for (const slot of calendar.value?.slots ?? []) {
    const key = dayKey(slot.startsAt)
    if (!grouped.has(key)) grouped.set(key, [])
    grouped.get(key)!.push(slot)
  }
  return grouped
})

async function load() {
  try {
    calendar.value = await api<PublicCalendar>(path)
    document.title = (calendar.value.business || calendar.value.name) + ' — Slotbook'
    if (!days.value.has(selected.value)) selected.value = Array.from(days.value.keys())[0] ?? ''
  } catch (e) {
    error.value = message(e)
    calendar.value = undefined
  }
}
onMounted(load)

function choose(iso: string) {
  start.value = iso
  error.value = ''
  window.scrollTo(0, 0)
}

async function confirmBooking(account?: Session) {
  if (busy.value) return
  if (account) session.value = account
  changeUser.value = false
  error.value = ''
  busy.value = true
  try {
    await api(path + '/bookings', 'POST', { startsAt: start.value })
    done.value = true
  } catch (e) {
    error.value = message(e)
    if (e instanceof ApiError && e.status === 409) {
      start.value = ''
      await load()
    }
  } finally {
    busy.value = false
    window.scrollTo(0, 0)
  }
}
</script>

<template>
  <main class="workspace public">
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <template v-if="calendar">
      <template v-if="!start">
        <div class="host">
          <div class="avatar" aria-hidden="true">{{ calendar.name.slice(0, 1) }}</div>
          <div class="host-name">
            <h1>{{ calendar.business || calendar.name }}</h1>
            <p v-if="calendar.business">{{ calendar.name }}</p>
          </div>
          <div class="meta">
            <span><Clock3 />60 минут</span>
            <span v-if="calendar.capacity > 1"><UsersRound />До {{ calendar.capacity }} человек</span>
            <span v-else><UserRound />Индивидуально</span>
            <span><Globe2 />МСК</span>
          </div>
        </div>
        <div v-if="selected" class="picker">
          <MonthView v-model="selected" :days="new Set(days.keys())" :today="calendar.today" />
          <section aria-label="Свободное время">
            <h2 aria-live="polite">{{ date(selected) }}</h2>
            <div class="slots">
              <button v-for="slot in days.get(selected)" :key="slot.startsAt" class="slot" @click="choose(slot.startsAt)">
                {{ time(slot.startsAt) }}
                <span v-if="calendar.capacity > 1">{{ places(slot.remaining) }}</span>
              </button>
            </div>
          </section>
        </div>
        <p v-else class="lead">Свободных мест пока нет. Проверьте расписание позже.</p>
      </template>
      <section v-else class="confirm">
        <div v-if="done" class="success"><Check /></div>
        <button v-else class="back" :disabled="busy" @click="choose('')"><ArrowLeft /> Выбрать другое время</button>
        <h1>{{ done ? 'Вы записаны' : 'Ваша запись' }}</h1>
        <div class="summary">
          <CalendarDays />
          <div>
            <h3>{{ date(start) }}</h3>
            <p>{{ interval(start) }} МСК</p>
            <p class="muted">{{ calendar.business ? calendar.business + ', ' : '' }}{{ calendar.name }}</p>
          </div>
        </div>
        <a v-if="done" class="primary wide" href="/bookings">Мои записи</a>
        <IdentityForm v-else-if="!user || changeUser" mode="book" @signed-in="confirmBooking" />
        <template v-else>
          <div class="book-as">
            <div>
              <h3>{{ user.firstName }} {{ user.lastName }}</h3>
              <p class="muted">{{ user.phone }}</p>
            </div>
            <button type="button" class="back" @click="changeUser = true">Другой номер</button>
          </div>
          <button class="primary wide" :disabled="busy" @click="confirmBooking()">{{ busy ? 'Сохраняем…' : 'Записаться' }}</button>
        </template>
      </section>
    </template>
    <p v-else-if="!error" class="muted">Загружаем расписание…</p>
  </main>
</template>

<style scoped>
.public { max-width: 920px }
.error { text-align: center; margin-bottom: 24px }
.host, .meta, .meta span, .summary, .book-as, .success { display: flex; align-items: center }
.host { gap: 18px; border-bottom: 1px solid var(--line); padding-bottom: 32px; margin-bottom: 40px }
.avatar { display: grid; place-items: center; width: 60px; height: 60px; flex: none; background: var(--soft); color: var(--blue); font-size: 26px; border-radius: 50%; font-weight: 600 }
.host-name { margin-right: auto; overflow-wrap: anywhere }
.host-name h1 { font-size: clamp(24px, 2.6vw, 32px) }
.host-name p { color: var(--muted); margin-top: 4px }
.meta { gap: 20px; font-size: 14px; color: var(--muted); flex: none }
.meta span { gap: 7px }
.picker { display: grid; grid-template-columns: 1fr 1fr; gap: clamp(40px, 8vw, 104px) }
.picker h2 { line-height: 36px; margin-bottom: 28px }
.slots { display: grid; grid-template-columns: repeat(3, 1fr); gap: 12px }
.slot { display: grid; gap: 2px; padding: 12px 4px; color: var(--blue); border: 1px solid #bec5f8; border-radius: 10px; font-weight: 580; font-size: 17px; font-variant-numeric: tabular-nums }
.slot span { color: var(--muted); font-size: 13px; font-weight: 450 }
.slot:hover { border-color: var(--blue); background: var(--soft) }
.confirm { display: grid; gap: 26px; max-width: 440px; margin: auto; overflow-wrap: anywhere }
.summary { gap: 16px; padding: 22px; background: var(--wash); align-items: flex-start; border-radius: 16px }
.summary > svg { width: 24px; height: 24px; color: var(--blue) }
.summary .muted { margin-top: 6px }
.book-as { gap: 16px; justify-content: space-between }
.book-as button { color: var(--blue); flex-shrink: 0 }
.success { background: #d9f9b4; width: 58px; height: 58px; justify-content: center; border-radius: 50% }
.success svg { width: 30px; height: 30px; stroke-width: 2.5 }
@media (max-width: 800px) {
  .host { flex-wrap: wrap }
  .host-name { flex: 1 }
  .meta { width: 100% }
  .picker { gap: 32px }
}
@media (max-width: 720px) {
  .public { max-width: 450px }
  .picker { grid-template-columns: 1fr }
  .picker h2 { margin-bottom: 14px; line-height: 1.4 }
  .avatar { width: 46px; height: 46px; font-size: 20px }
  .host { gap: 13px; padding-bottom: 20px; margin-bottom: 20px }
  .host-name p { margin: 0; font-size: 14px }
  .meta { gap: 12px; font-size: 13px; flex-wrap: wrap }
  .meta span { gap: 4px }
  .meta svg { width: 15px }
  .slots { gap: 8px }
  .slot { padding: 10px 0 }
  .confirm { gap: 20px }
}
</style>

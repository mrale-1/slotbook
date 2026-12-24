<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { CalendarDays, Phone, X } from '@lucide/vue'
import { api, message, session } from './api'
import { date, interval } from './format'

interface Visit {
  id: number
  startsAt: string
  name: string
  cancelled: boolean
  business: string
  slug: string
}

interface Appointment {
  startsAt: string
  name: string
  phone: string
}

const props = defineProps<{ agenda: boolean }>()
const visits = ref<Visit[]>([])
const clients = ref<Appointment[]>([])
const history = ref(false)
const loaded = ref(false)
const now = ref(Date.now())
const error = ref('')
const modal = ref<HTMLDialogElement>()
const selected = ref<Visit>()
const busy = ref(false)
const toast = ref('')
const visible = computed(() => {
  const list = visits.value.filter(item => (item.cancelled || Date.parse(item.startsAt) <= now.value) === history.value)
  return history.value ? list.reverse() : list
})

async function load() {
  error.value = ''
  try {
    if (props.agenda) clients.value = await api('/agenda')
    else visits.value = await api('/bookings')
    now.value = Date.now()
    loaded.value = true
  } catch (e) {
    error.value = message(e)
  }
}
onMounted(load)
function ask(item: Visit) {
  selected.value = item
  modal.value?.showModal()
}
async function cancel() {
  if (!selected.value || busy.value) return
  busy.value = true
  error.value = ''
  try {
    await api('/bookings/' + selected.value.id, 'DELETE')
    selected.value.cancelled = true
    toast.value = 'Запись отменена'
    window.setTimeout(() => { toast.value = '' }, 3000)
  } catch (e) {
    await load()
    error.value = message(e)
  } finally {
    busy.value = false
    modal.value?.close()
  }
}
</script>

<template>
  <main class="narrow">
    <div class="page-title">
      <h1>{{ agenda ? 'Записи клиентов' : 'Мои записи' }}</h1>
      <span class="muted">Москва, UTC+3</span>
    </div>
    <p v-if="error" class="error" role="alert">{{ error }}</p>
    <template v-if="loaded && agenda">
      <div v-if="!clients.length" class="empty">
        <CalendarDays /><h2>Пока нет записей</h2>
        <a v-if="session.calendar?.hours.length" :href="'/c/'+session.calendar.slug">Открыть календарь</a>
        <a v-else href="/schedule">Настроить расписание</a>
      </div>
      <div v-for="(client, i) in clients" :key="i" class="row">
        <div><h3>{{ date(client.startsAt) }}</h3>{{ interval(client.startsAt) }}</div>
        <div class="info">{{ client.name }}</div>
        <a :href="'tel:' + client.phone"><Phone />{{ client.phone }}</a>
      </div>
    </template>
    <template v-else-if="loaded">
      <div class="filters">
        <button :aria-pressed="!history" @click="history = false">Предстоящие</button>
        <button :aria-pressed="history" @click="history = true">История</button>
      </div>
      <div v-if="!visible.length" class="empty">
        <CalendarDays />
        <h2>{{ history ? 'История пока пуста' : 'Нет предстоящих записей' }}</h2>
        <p v-if="!history" class="muted">Для записи откройте ссылку от специалиста.</p>
      </div>
      <div v-for="visit in visible" :key="visit.id" class="row">
        <div>
          <h3>{{ date(visit.startsAt) }}</h3>
          {{ interval(visit.startsAt) }}
        </div>
        <div class="info">
          <a :href="'/c/'+visit.slug">{{ visit.business || visit.name }}</a>
          <p v-if="visit.business" class="muted">{{ visit.name }}</p>
        </div>
        <button v-if="!history" class="secondary" @click="ask(visit)">Отменить</button>
        <span v-else class="muted">{{ visit.cancelled ? 'Отменена' : 'Прошла' }}</span>
      </div>
    </template>
    <div role="status"><div v-if="toast" class="toast">{{ toast }}</div></div>
    <dialog ref="modal" aria-labelledby="dialog-title">
      <button class="icon close" aria-label="Закрыть" @click="modal?.close()"><X /></button>
      <h2 id="dialog-title">Отменить запись?</h2>
      <template v-if="selected">
        <p>{{ selected.business || selected.name }}</p>
        <p class="muted">{{ date(selected.startsAt) }}, {{ interval(selected.startsAt) }} МСК</p>
      </template>
      <div class="actions">
        <button class="secondary" @click="modal?.close()">Оставить</button>
        <button class="danger" :disabled="busy" @click="cancel">Отменить запись</button>
      </div>
    </dialog>
  </main>
</template>

<style scoped>
.filters, .row, .actions, .row a { display: flex; align-items: center }
.filters { gap: 6px; margin-bottom: 12px }
.filters button { color: var(--muted); font-weight: 500; font-size: 15px; padding: 9px 16px; border-radius: 9px }
.filters button[aria-pressed=true] { color: var(--blue); background: var(--soft) }
.row { gap: 24px; padding: 26px 0; border-bottom: 1px solid var(--line); overflow-wrap: anywhere }
.row div:first-child { width: 230px }
.row .info { flex: 1 }
.row a { gap: 7px; font-size: 15px }
.row > a { font-variant-numeric: tabular-nums }
.row .secondary { min-height: 38px; font-size: 14px; padding: 0 15px; font-weight: 490 }
.empty { padding: 80px 0; text-align: center }
.empty svg { width: 36px; height: 36px; color: var(--blue); margin-bottom: 12px }
.empty h2 { margin-bottom: 8px }
dialog { width: min(430px, 94vw); border-radius: 20px; padding: 32px; border: 0; color: var(--ink); overflow-wrap: anywhere }
dialog::backdrop { background: #10152b63 }
dialog h2 { margin-bottom: 20px }
.close { position: absolute; right: 18px; top: 18px }
.actions { margin-top: 28px; justify-content: flex-end; gap: 12px }
@media (max-width: 700px) {
  .row { display: grid; grid-template-columns: 1fr auto; gap: 12px; padding: 20px 0 }
  .row div:first-child { width: auto }
  .row div:first-child h3 { font-size: 16px }
  .row > button, .row > span { grid-area: 1 / 2 }
  .row > a, .row > .info { grid-column: 1 / -1 }
  dialog { padding: 24px 18px }
  .actions { justify-content: start; gap: 8px }
  .actions button { padding: 0 10px; font-size: 14px }
}
</style>

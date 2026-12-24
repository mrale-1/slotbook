<script setup lang="ts">
import { computed } from 'vue'
import { ChevronLeft, ChevronRight } from '@lucide/vue'
import { capitalize, date } from './format'

const props = defineProps<{ today: string; days: Set<string> }>()
const selected = defineModel<string>({ required: true })
const current = computed(() => selected.value.slice(0, 7))
const weekdays = ['Пн', 'Вт', 'Ср', 'Чт', 'Пт', 'Сб', 'Вс']

function monthStart(offset = 0) {
  const d = new Date(current.value + '-01T00:00:00Z')
  d.setUTCMonth(d.getUTCMonth() + offset)
  return d
}
const first = computed(() => monthStart())
const label = computed(() => capitalize(first.value.toLocaleDateString('ru', { month: 'long', timeZone: 'UTC' })) + ' ' + first.value.getUTCFullYear())
const padding = computed(() => (first.value.getUTCDay() + 6) % 7)
const daysInMonth = computed(() => (monthStart(1).getTime() - first.value.getTime()) / 86400000)

function key(day: number) {
  return current.value + '-' + String(day).padStart(2, '0')
}
const months = computed(() => [...new Set(Array.from(props.days, day => day.slice(0, 7)))])
function adjacent(offset: number) {
  const month = months.value[months.value.indexOf(current.value) + offset]
  if (!month) return
  return Array.from(props.days).find(day => day.startsWith(month))
}
function move(offset: number) {
  const next = adjacent(offset)
  if (next) selected.value = next
}
</script>

<template>
  <section class="month" aria-label="Выберите дату">
    <div class="month-header">
      <h2 aria-live="polite">{{ label }}</h2>
      <button class="icon" :disabled="!adjacent(-1)" @click="move(-1)" aria-label="Предыдущий месяц"><ChevronLeft /></button>
      <button class="icon" :disabled="!adjacent(1)" @click="move(1)" aria-label="Следующий месяц"><ChevronRight /></button>
    </div>
    <div class="dates">
      <span v-for="name in weekdays" :key="name" class="weekday">{{ name }}</span>
      <span v-for="i in padding" :key="'p'+i"></span>
      <button v-for="day in daysInMonth" :key="key(day)" :disabled="!days.has(key(day))"
              :aria-current="key(day) === today ? 'date' : undefined"
              :aria-label="date(key(day))" :aria-pressed="selected === key(day)" @click="selected = key(day)">
        {{ day }}
      </button>
    </div>
  </section>
</template>

<style scoped>
.month-header { display: flex; align-items: center; gap: 6px; margin-bottom: 20px }
.month-header h2 { flex: 1 }
.dates { display: grid; grid-template-columns: repeat(7, 1fr); gap: 8px; text-align: center; justify-items: center }
.weekday { font-size: 13px; font-weight: 500; color: var(--muted); line-height: 28px }
.dates button { width: 100%; aspect-ratio: 1; position: relative; font-weight: 570; color: var(--blue); background: var(--soft); border-radius: 50%; font-variant-numeric: tabular-nums }
.dates button:disabled { background: white; color: #a4aaba; font-weight: 410 }
.dates button[aria-current]::after { content: ''; position: absolute; width: 4px; height: 4px; border-radius: 50%; background: currentColor; bottom: 10%; left: calc(50% - 2px) }
.dates button:enabled:hover { background: #dce1ff }
.dates button[aria-pressed=true]:enabled { background: var(--blue); color: white }
@media (max-width: 540px) {
  .dates { gap: 5px }
  .month-header { margin-bottom: 10px }
  .dates button { font-size: 15px }
}
</style>

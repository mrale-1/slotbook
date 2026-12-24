<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { CheckCircle2, RefreshCw, Send } from '@lucide/vue'
import { api, message } from './api'

interface Delivery {
  bookingId: number
  attempts: number
  createdAt: string
  sentAt: string | null
  nextAttempt: string
}

interface TestResult {
  status: number
  sentAt: string
  event: { id: string }
}

document.title = 'Демо вебхуков — Slotbook'
const deliveries = ref<Delivery[]>([])
const test = ref<TestResult>()
const sending = ref(false)
const loading = ref(false)
const testError = ref('')
const logError = ref('')
const stamp = new Intl.DateTimeFormat('ru', {
  timeZone: 'Europe/Moscow', day: '2-digit', month: '2-digit',
  hour: '2-digit', minute: '2-digit', second: '2-digit',
})
const when = (iso: string) => stamp.format(new Date(iso))
const plural = new Intl.PluralRules('ru')
const attemptWord = (n: number) => {
  switch (plural.select(n)) {
    case 'one': return 'попытка'
    case 'few': return 'попытки'
    default: return 'попыток'
  }
}
let timer = 0

async function load() {
  if (loading.value || document.hidden) return
  loading.value = true
  try {
    deliveries.value = await api<Delivery[]>('/demo/webhooks')
    logError.value = ''
  } catch (e) {
    logError.value = message(e)
  } finally {
    loading.value = false
  }
}

async function send() {
  if (sending.value) return
  sending.value = true
  testError.value = ''
  test.value = undefined
  try {
    test.value = await api<TestResult>('/demo/webhooks/test', 'POST')
  } catch (e) {
    testError.value = message(e)
  } finally {
    sending.value = false
  }
}

onMounted(() => {
  load()
  timer = window.setInterval(load, 3000)
})
onUnmounted(() => clearInterval(timer))
</script>

<template>
  <header class="topbar">
    <div class="topbar-inner">
      <a class="brand" href="/"><img src="/favicon.svg" width="32" height="32" alt="" />Slotbook</a>
      <span class="muted">Деморежим</span>
    </div>
  </header>
  <main class="narrow">
    <div class="page-title">
      <h1>Вебхуки</h1>
      <button class="primary" :disabled="sending" @click="send">
        <Send />{{ sending ? 'Отправляем…' : 'Отправить тест' }}
      </button>
    </div>
    <p class="endpoint"><code>POST</code> /demo/webhook</p>
    <p class="muted">Тест отправит пример события на локальный приёмник. Календарь не изменится.</p>
    <p v-if="testError" class="error" role="alert">{{ testError }}</p>
    <div v-if="test" class="result">
      <div class="receipt" role="status">
        <CheckCircle2 /> Тест доставлен <b>HTTP {{ test.status }}</b>
        <span class="muted">{{ when(test.sentAt) }} МСК</span>
      </div>
      <details>
        <summary>Тело запроса</summary>
        <pre>{{ JSON.stringify(test.event, null, 2) }}</pre>
      </details>
    </div>

    <section>
      <div class="log-title">
        <h2>Журнал доставки</h2>
        <button class="icon" title="Обновить журнал" aria-label="Обновить журнал" :disabled="loading" @click="load">
          <RefreshCw />
        </button>
      </div>
      <p v-if="logError" class="error" role="alert">{{ logError }}</p>
      <p v-else-if="!deliveries.length && !loading" class="muted">Здесь появятся события после первой записи клиента.</p>
      <div v-if="deliveries.length" class="log">
        <div class="row heading muted">
          <span>Событие</span><span>Попытки</span><span>Статус</span><span>Время, МСК</span>
        </div>
        <div v-for="item in deliveries" :key="item.bookingId" class="row">
          <span>booking.created <b>#{{ item.bookingId }}</b></span>
          <span>{{ item.attempts }} <span class="mobile">{{ attemptWord(item.attempts) }}</span></span>
          <span class="state" :class="{ sent: item.sentAt }">
            {{ item.sentAt ? 'Доставлено' : item.attempts ? 'Повтор' : 'В очереди' }}
          </span>
          <time :title="item.sentAt ? 'Доставлено' : item.attempts ? 'Следующая попытка' : 'Создано'">
            {{ when(item.sentAt ?? (item.attempts ? item.nextAttempt : item.createdAt)) }}
            <span class="mobile">МСК</span>
          </time>
        </div>
      </div>
    </section>
  </main>
</template>

<style scoped>
.page-title { margin-bottom: 26px }
.endpoint { margin-bottom: 9px; font-size: 16px; font-weight: 500 }
code { background: var(--soft); color: var(--blue); border-radius: 6px; padding: 3px 7px; font-size: 13px; margin-right: 4px }
section { margin-top: 44px }
.result { padding: 18px 20px; margin-top: 22px; background: var(--wash); border-radius: 12px }
.receipt, .log-title, .state { display: flex; align-items: center; gap: 8px }
.receipt { font-weight: 550; flex-wrap: wrap }
.receipt .muted { margin-left: auto }
.receipt svg, .sent { color: #176444 }
.receipt b { font-size: 14px; font-weight: 500 }
details { margin-top: 12px }
summary { color: var(--blue); cursor: pointer; font-size: 14px }
pre { margin-bottom: 0; font-size: 13px; overflow-wrap: anywhere; white-space: pre-wrap }
.error { margin-top: 16px }
.log-title { justify-content: space-between; margin-bottom: 16px }
.row { display: grid; align-items: center; grid-template-columns: 2fr 1fr 1.4fr auto; min-height: 56px; gap: 8px; border-bottom: 1px solid var(--line); font-variant-numeric: tabular-nums; font-size: 15px }
.row span:nth-child(2) { text-align: center }
.row > :last-child { min-width: 128px; text-align: right }
.row b { color: var(--muted); font-weight: 450 }
.state::before { content: ''; width: 7px; height: 7px; border-radius: 50%; background: #d89624 }
.sent::before { background: #26976b }
.heading { min-height: 38px; font-size: 13px }
.mobile { display: none }
@media (max-width: 650px) {
  .row { grid-template-columns: 1fr auto; padding: 14px 0; gap: 6px; font-size: 14px }
  .row > span:nth-child(2) { grid-area: 2 / 1; text-align: left }
  .row > span:nth-child(2), time { color: var(--muted); font-size: 13px }
  .state { justify-self: end; gap: 5px }
  .heading { display: none }
  .mobile { display: inline }
  .receipt .muted { width: 100% }
  .result { padding: 14px }
  .page-title .primary { min-height: 42px; padding: 0 12px; font-size: 14px }
}
</style>

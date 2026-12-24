<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { LogOut } from '@lucide/vue'
import { api, message, getSession, session, sessionChanges, type Session } from './api'
import IdentityForm from './IdentityForm.vue'
import CalendarArt from './CalendarArt.vue'
import Schedule from './Schedule.vue'
import Booking from './Booking.vue'
import Visits from './Visits.vue'

const path = location.pathname
const publicSlug = path.startsWith('/c/') ? path.slice(3) : ''
const isAuth = path === '/' || path === '/login'
const user = computed(() => session.value.user)
const admin = computed(() => session.value.calendar)
const ready = ref(false)
const error = ref('')
const home = computed(() => admin.value ? '/schedule' : '/bookings')
sessionChanges.onmessage = () => location.reload()

onMounted(async () => {
  try {
    session.value = await getSession()
    if (isAuth && user.value) return location.replace(home.value)
    if (!isAuth && !publicSlug && !user.value) return location.replace('/login')
    ready.value = true
  } catch (e) {
    error.value = message(e)
  }
})

async function logout() {
  try {
    await api('/session', 'DELETE')
    location.replace(publicSlug ? path : '/login')
  } catch (e) {
    error.value = message(e)
  }
}

function signedIn(account: Session) {
  session.value = account
  location.replace(home.value)
}
</script>

<template>
  <header class="topbar" :class="{ 'has-nav': user && !publicSlug && !isAuth }">
    <div class="topbar-inner">
      <a class="brand" :href="user ? home : '/'">
        <img src="/favicon.svg" width="32" height="32" alt="" />Slotbook
      </a>
      <template v-if="ready">
        <div v-if="isAuth" class="auth-nav">
          <template v-if="path === '/'">
            <span>Уже есть аккаунт?</span><a href="/login">Войти</a>
          </template>
          <a v-else href="/">Создать календарь</a>
        </div>
        <a v-else-if="publicSlug" class="client-link" :href="user ? '/bookings' : '/login'">Мои записи</a>
        <template v-else-if="user">
          <nav aria-label="Личный кабинет">
            <a v-if="admin" href="/schedule" :aria-current="path === '/schedule' ? 'page' : undefined">Расписание</a>
            <a v-if="admin" href="/agenda" :aria-current="path === '/agenda' ? 'page' : undefined">Клиенты</a>
            <a href="/bookings" :aria-current="path === '/bookings' ? 'page' : undefined">Мои записи</a>
            <a v-if="!admin" href="/schedule" :aria-current="path === '/schedule' ? 'page' : undefined">Создать календарь</a>
          </nav>
          <div class="account">
            <span :title="user.phone">{{ user.firstName }} {{ user.lastName }}</span>
            <button type="button" class="icon" @click="logout" title="Выйти" aria-label="Выйти"><LogOut /></button>
          </div>
        </template>
        <a v-else href="/login">Войти</a>
      </template>
    </div>
  </header>
  <p v-if="error" class="alert" role="alert">{{ error }}</p>
  <template v-if="ready">
    <main v-if="isAuth" class="auth-page">
      <div class="auth-content">
        <IdentityForm :mode="path === '/' ? 'register' : 'login'" @signed-in="signedIn" />
      </div>
      <CalendarArt />
    </main>
    <Booking v-else-if="publicSlug" :slug="publicSlug" />
    <main v-else-if="!user" class="narrow">
      <h1>Сессия истекла</h1>
      <a class="primary" href="/login">Войти заново</a>
    </main>
    <Schedule v-else-if="path === '/schedule'" />
    <Visits v-else :agenda="path === '/agenda'" />
  </template>
</template>

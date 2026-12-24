<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { ArrowLeft } from '@lucide/vue'
import { api, message, getSession, ApiError, type Session } from './api'
import { maskPhone } from './phone'

const props = defineProps<{ mode: 'register' | 'book' | 'login' }>()
const emit = defineEmits<{ signedIn: [account: Session] }>()
const register = props.mode === 'register'
const booking = props.mode === 'book'
const login = props.mode === 'login'
const confirmLabel = { register: 'Создать календарь', login: 'Войти', book: 'Подтвердить запись' }[props.mode]
const firstName = ref('')
const lastName = ref('')
const phone = ref('')
const business = ref('')
const code = ref('')
const verifying = ref(false)
const codeField = ref<HTMLInputElement>()
const phoneField = ref<HTMLInputElement>()
const busy = ref(false)
const error = ref('')

function updatePhone(e: Event) {
  phone.value = maskPhone(e.target as HTMLInputElement, (e as InputEvent).inputType)
  error.value = ''
}

function edit() {
  verifying.value = false
  error.value = ''
  code.value = ''
}

async function submit() {
  if (busy.value) return
  error.value = ''
  if (!verifying.value) {
    const clean = phone.value.replace(/[\s()-]/g, '')
    if (!/^\+(7\d{10}|[1-689]\d{7,14})$/.test(clean)) {
      error.value = 'Проверьте номер телефона и код страны.'
      phoneField.value?.focus()
      return
    }
    if (!login && [firstName.value, lastName.value].some(name => !/\p{L}/u.test(name))) {
      error.value = 'Укажите имя и фамилию.'
      return
    }
    if (login) {
      busy.value = true
      try {
        await api('/session/check', 'POST', { phone: clean })
      } catch (e) {
        error.value = message(e)
        phoneField.value?.focus()
        return
      } finally {
        busy.value = false
      }
    }
    verifying.value = true
    await nextTick()
    codeField.value?.focus()
    return
  }
  busy.value = true
  try {
    await api('/session', 'POST', {
      phone: phone.value, code: code.value, firstName: firstName.value,
      lastName: lastName.value, admin: register, business: business.value,
    })
    emit('signedIn', await getSession())
  } catch (e) {
    if (e instanceof ApiError && e.status === 404) edit()
    error.value = message(e)
    codeField.value?.select()
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <form class="identity" @submit.prevent="submit">
    <template v-if="!verifying">
      <h1 v-if="!booking">{{ register ? 'Создать календарь' : 'Вход в Slotbook' }}</h1>
      <h2 v-else>Ваши данные</h2>
      <p v-if="register" class="lead">Настройте расписание и принимайте записи по ссылке.</p>
      <div v-if="!login" class="names">
        <label>Имя<input v-model.trim="firstName" autocomplete="given-name" required maxlength="60" placeholder="Анна" /></label>
        <label>Фамилия<input v-model.trim="lastName" autocomplete="family-name" required maxlength="60" placeholder="Соколова" /></label>
      </div>
      <label>Телефон
        <input ref="phoneField" :value="phone" type="tel" autocomplete="tel" required :readonly="busy"
               placeholder="+7 (999) 000-00-00" @input="updatePhone" />
      </label>
      <label v-if="register">Название бизнеса <span class="optional">необязательно</span>
        <input v-model.trim="business" autocomplete="organization" maxlength="90" placeholder="Студия йоги" />
      </label>
    </template>
    <template v-else>
      <button type="button" class="back" @click="edit"><ArrowLeft /> Изменить данные</button>
      <h1 v-if="!booking">Подтвердите номер</h1>
      <h2 v-else>Подтвердите номер</h2>
      <p class="lead">{{ phone }}</p>
      <label>Код подтверждения
        <input v-model="code" class="code" ref="codeField" inputmode="numeric" autocomplete="one-time-code"
               pattern="[0-9]{4}" required maxlength="4" placeholder="••••" aria-describedby="hint" />
      </label>
      <p class="hint" id="hint">Тестовый код <strong>0000</strong>. СМС не отправляется.</p>
    </template>
    <p v-if="error" role="alert" class="error">{{ error }}</p>
    <button class="primary wide" :disabled="busy">
      {{ busy ? 'Подождите…' : verifying ? confirmLabel : 'Продолжить' }}
    </button>
  </form>
</template>

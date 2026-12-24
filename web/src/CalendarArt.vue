<script setup lang="ts">
import { capitalize } from './format'

const today = new Date()
const day = today.toLocaleDateString('ru', { day: 'numeric', timeZone: 'Europe/Moscow' })
const month = capitalize(today.toLocaleDateString('ru', { month: 'long', timeZone: 'Europe/Moscow' }))
</script>

<template>
  <div class="art" aria-hidden="true">
    <svg viewBox="0 0 510 550" xmlns="http://www.w3.org/2000/svg">
      <defs>
        <pattern id="grid" width="46" height="46" patternUnits="userSpaceOnUse">
          <path d="M46 0H0V46" fill="none" stroke="#BAC5FB" stroke-width="1.5" />
        </pattern>
      </defs>
      <rect width="510" height="550" fill="#e2e8ff" />
      <rect width="510" height="550" fill="url(#grid)" />
      <circle cx="250" cy="275" r="189" fill="#bcc9ff" />
      <g transform="rotate(-11 232 255)">
        <rect x="101" y="146" width="276" height="270" rx="32" fill="#889af3" />
        <rect x="94" y="134" width="276" height="270" rx="32" fill="#f3f5ff" stroke="#182556" stroke-width="3" />
        <rect x="94" y="124" width="276" height="270" rx="32" fill="#fff" stroke="#182556" stroke-width="3" />
        <path d="M94 205V156a32 32 0 0 1 32-32h212a32 32 0 0 1 32 32v49Z" fill="#414cef" stroke="#182556" stroke-width="3" />
        <g v-for="x in [141, 321]" :key="x">
          <circle :cx="x" cy="152" r="13" fill="#182556" />
          <rect :x="x-7" y="100" width="14" height="55" rx="7" stroke="#182556" stroke-width="3" fill="#fff" />
        </g>
        <text x="232" y="178" fill="white" text-anchor="middle" font-weight="570" font-size="27">{{ month }}</text>
        <text x="214" y="345" fill="#182556" text-anchor="middle" font-weight="680" letter-spacing="-7" font-size="142">{{ day }}</text>
      </g>
      <g transform="translate(356 374) rotate(13)">
        <circle cx="7" cy="9" r="89" fill="#182556" />
        <circle r="89" fill="#d0fa85" stroke="#182556" stroke-width="3" />
        <path v-for="i in 12" :key="i" :transform="'rotate(' + i*30 + ')'" d="M0 -76v8" stroke="#182556" stroke-width="4" stroke-linecap="round" />
        <path d="M-39-21L0 0L22-51" stroke="#182556" stroke-linecap="round" stroke-linejoin="round" stroke-width="10" fill="none" />
        <circle r="9" fill="#182556"/>
        <circle r="3" fill="#fff"/>
      </g>
      <g fill="#182556">
        <path d="M387 61q0 26 26 26-26 0-26 26 0-26-26-26 26 0 26-26"/>
        <path d="M419 102q0 13 13 13-13 0-13 13 0-13-13-13 13 0 13-13M88 374q0 20 20 20-20 0-20 20 0-20-20-20 20 0 20-20"/>
      </g>
    </svg>
  </div>
</template>

<style scoped>
.art {
  border-radius: 30px;
  overflow: hidden;
  align-self: center;
}
.art svg { display: block; width: 100% }
@media (max-width: 800px) {
  .art { display: none }
}
</style>

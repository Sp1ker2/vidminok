<script setup lang="ts">
import { computed, ref } from 'vue'
import { ask } from './engine'

const sets = [['товар', 'товари', 'товарів'], ['людина', 'людини', 'людей'], ['година', 'години', 'годин'], ['яблуко', 'яблука', 'яблук']] as const
const n = ref(3)
const set = ref(0)
const count = computed(() => {
  const [one, few, many] = sets[set.value]!
  const r = ask<{ form: string }>('/v1/count', { n: String(n.value), one, few, many })
  return r ? (r.ok ? r.data.form : '') : few
})
const step = (by: number) => { n.value = Math.min(999, Math.max(0, n.value + by)) }

const amount = ref('1250,40')
const currency = ref<'UAH' | 'USD' | 'EUR'>('UAH')
const signs = { UAH: '₴', USD: '$', EUR: '€' }
const money = computed(() => ask<{ text: string }>('/v1/money', { amount: amount.value.replace(/\s/g, ''), currency: currency.value }) ?? { ok: true as const, data: { text: 'одна тисяча двісті п’ятдесят гривень 40 копійок' } })
const first = (s: string) => s.charAt(0).toUpperCase() + s.slice(1)
</script>

<template>
  <div class="two">
    <section class="band count" aria-labelledby="count">
      <h2 id="count">Слово саме стає в потрібну форму</h2>
      <p class="sum" role="status"><span class="n">{{ n }}</span> <span>{{ count }}</span></p>
      <div class="row">
        <button type="button" aria-label="Менше" :disabled="n === 0" @click="step(-1)">−</button>
        <input v-model.number="n" type="range" min="0" max="125" aria-label="Число" />
        <button type="button" aria-label="Більше" @click="step(1)">+</button>
      </div>
      <div class="row wrap" role="group" aria-label="Слово">
        <button v-for="(s, i) in sets" :key="s[0]" type="button" :aria-pressed="i === set" @click="set = i">{{ s[0] }}</button>
      </div>
    </section>
    <section class="band money" aria-labelledby="money">
      <h2 id="money">Сума словами для рахунка й договору</h2>
      <div class="bill">
        <div class="total">
          <label for="amount">До сплати</label>
          <input id="amount" v-model="amount" inputmode="decimal" maxlength="20" autocomplete="off" :aria-invalid="!money.ok" aria-describedby="words" />
          <span aria-hidden="true">{{ signs[currency] }}</span>
        </div>
        <p id="words" role="status" :class="{ bad: !money.ok }">{{ money.ok ? first(money.data.text) : first(money.message) }}</p>
      </div>
      <div class="row wrap" role="group" aria-label="Валюта">
        <button v-for="(name, id) in { UAH: 'гривня', USD: 'долар', EUR: 'євро' }" :key="id" type="button" :aria-pressed="currency === id" @click="currency = id">{{ name }}</button>
      </div>
    </section>
  </div>
</template>

<style scoped>
.two { display: grid; grid-template-columns: 1fr 1fr; }
.band { display: grid; align-content: start; gap: 22px; }
.count { background: var(--sun); color: #2a1a00; }
.money { background: var(--second); }
.sum { font-size: clamp(40px, 6vw, 84px); font-weight: 700; line-height: 1.05; letter-spacing: -.03em; white-space: nowrap; }
.n { font-variant-numeric: tabular-nums; }
.row { display: flex; gap: 10px; align-items: center; }
.wrap { flex-wrap: wrap; }
.count input { flex: 1; accent-color: #2a1a00; height: 44px; }
.count button { background: none; border-color: #2a1a00; color: inherit; min-width: 48px; }
.count button[aria-pressed='true'] { background: #2a1a00; color: var(--sun); }
.bill { background: var(--paper); border-radius: 4px; padding: clamp(18px, 3vw, 30px); display: grid; gap: 18px; min-height: 190px; align-content: space-between; }
.total { display: flex; flex-wrap: wrap; align-items: baseline; gap: 4px 12px; font-size: clamp(28px, 4vw, 46px); font-weight: 700; padding-bottom: 14px; border-bottom: 2px dashed var(--line); }
.total label { font-size: 17px; font-weight: 500; flex-basis: 100%; }
.total input { flex: 1; min-width: 0; font: inherit; border: 0; background: none; color: inherit; padding: 0; border-radius: 4px; }
.bill p { font-size: 18px; line-height: 1.45; }
.bad { color: var(--bad); }
@media (min-width: 821px) { .count { padding-right: clamp(20px, 4vw, 72px); } .money { padding-left: clamp(20px, 4vw, 72px); } }
@media (max-width: 820px) { .two { grid-template-columns: minmax(0, 1fr); } }
</style>
